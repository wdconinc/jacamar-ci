// Package preparations realizes universal actions taken by different
// Jacamar applications / sub-commands to prepare for an upcoming
// CI job. Additionally stage specific triggers to the appropriate
// execution layer can be maintained here. Distinctions in workflows
// should be realized in the appropriate command package.
package preparations

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser/fullauth"
	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser/noauth"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command/bash"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command/downscope"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
)

var estValid func(configure.Options, envparser.ExecutorEnv) (authuser.Validators, error)

// StdError output provided message using mechanism appropriate to the current stage.
func StdError(c arguments.ConcreteArgs, message string, msg logging.Messenger, exit func()) {
	prefix := "Error encountered during job: %s"
	if c.Run != nil || c.Prepare != nil {
		msg.Warn(prefix, message)
	} else {
		msg.Stderr(prefix, message)
	}
	exit()
}

// JobContext generates AbstractExecutor struct with available context provided by the custom
// executor providing an established Configurer, ExecutorEnv, and stage specific values. All rules
// relating to logging (via Logrus) are also established.
func JobContext(c arguments.ConcreteArgs, exit func()) (*executors.AbstractExecutor, error) {
	cfg, err := newConfigurer(c)
	if err != nil {
		return nil, fmt.Errorf("unable to establish Configurer: %w", err)
	}

	env, err := newExecutorEnv(stateReq(c), c, cfg.Options())
	if err != nil {
		return nil, fmt.Errorf("unable to identify ExecutorEnv: %w", err)
	}

	ae := &executors.AbstractExecutor{
		Cfg: cfg,
		Env: env,
	}

	stageConfig(ae, c)
	execOptions(ae, c, exit)

	sysLog, err := logging.EstablishLogger(ae.Stage, ae.Cfg.Options(), ae.Env.RequiredEnv)
	ae.SysLog = sysLog

	if c.Config != nil && sysLog != nil {
		sysLog.Info(fmt.Sprintf("configuration file (%s) opened", c.Config.Configuration))
		sysLog.Debug(fmt.Sprintf("configuration contents: %+v", cfg.Options()))
	}

	return ae, err
}

// NewAuthorizedUser identifies required user context and updates the passed
// AbstractExecutor. It is expected that the JobContext has been identified prior.
func NewAuthorizedUser(ae *executors.AbstractExecutor, c arguments.ConcreteArgs) (err error) {
	var auth authuser.Authorized

	valid, err := estValid(ae.Cfg.Options(), ae.Env)
	if err != nil {
		return err
	}

	if c.NoAuth {
		auth, err = noauth.Factory{
			Env:   ae.Env,
			Opt:   ae.Cfg.Options(),
			Valid: valid,
			Msg:   ae.Msg,
		}.EstablishUser()
	} else {
		auth, err = fullauth.Factory{
			SysLog: ae.SysLog,
			Env:    ae.Env,
			Opt:    ae.Cfg.Options(),
			Valid:  valid,
			Msg:    ae.Msg,
		}.EstablishUser()
	}

	ae.Auth = auth
	return err
}

func newConfigurer(c arguments.ConcreteArgs) (configure.Configurer, error) {
	_, found := os.LookupEnv(configure.EnvVariable)
	if c.Config != nil {
		return configure.NewConfig(c.Config.Configuration)
	} else if !found && c.Cleanup != nil {
		return configure.NewConfig(c.Cleanup.Configuration)
	}
	return configure.NewConfig(configure.EnvVariable)
}

func newExecutorEnv(
	stateful bool,
	c arguments.ConcreteArgs,
	opt configure.Options,
) (env envparser.ExecutorEnv, err error) {
	env, err = envparser.Fetcher(stateful, c, opt)
	if err != nil {
		return envparser.ExecutorEnv{}, fmt.Errorf(
			"unable to parse runner environment: %w", err,
		)
	}
	return
}

// stateReq determines based upon stage if job (stateful) variables should be relied upon.
func stateReq(c arguments.ConcreteArgs) bool {
	_, found := os.LookupEnv("JACAMAR_CI_BASE_DIR")
	if c.Config != nil {
		return false
	} else if c.Cleanup != nil && !found {
		return false
	}
	return true
}

// stageConfig realizes stage specific configuration not maintained in other factories.
func stageConfig(ae *executors.AbstractExecutor, c arguments.ConcreteArgs) {
	switch {
	case c.Config != nil:
		ae.Stage = "config_exec"
	case c.Prepare != nil:
		ae.Stage = "prepare_exec"
	case c.Run != nil:
		ae.Stage = c.Run.Stage
		ae.ScriptPath = c.Run.Script
	case c.Cleanup != nil:
		ae.Stage = "cleanup_exec"
	}
}

// execOptions realizes the scoping and establishment of the configuration
// environment variable for sharing the contents of a --configuration
// amongst stages.
func execOptions(ae *executors.AbstractExecutor, c arguments.ConcreteArgs, exit func()) {
	req := true
	if c.Config != nil {
		req = false
	}

	ec, err := ae.Cfg.PrepareState(req)
	if err != nil {
		StdError(c,
			"unable to PrepareState for configuration (--configuration), please verify encoding",
			ae.Msg,
			exit,
		)
	}
	_ = os.Setenv(configure.EnvVariable, ec)
	ae.ExecOptions = ec
}

func NewCommander(
	ae *executors.AbstractExecutor,
	ctx context.Context,
	c arguments.ConcreteArgs,
) (command.Commander, error) {
	absCmdr := command.NewAbsCmdr(ctx, ae.Cfg.General(), ae.Msg)

	if c.NoAuth {
		return nonAuthLevel(absCmdr, ae), nil
	}

	return authorizationLevel(absCmdr, ae, c)
}

func authorizationLevel(
	absCmdr *command.AbstractCommander,
	ae *executors.AbstractExecutor,
	c arguments.ConcreteArgs,
) (command.Commander, error) {
	absCmdr.EnableNotifyTerm()

	var cmdr command.Commander
	var err error

	factory := downscope.Factory{
		AbsCmdr:  absCmdr,
		SysLog:   ae.SysLog,
		Cfg:      ae.Cfg,
		AuthUser: ae.Auth,
		Concrete: c,
	}

	target := strings.ToLower(ae.Cfg.Auth().Downscope)
	switch target {
	case "setuid":
		cmdr = factory.CreateSetuidShell(ae.Env.StatefulEnv)
	case "sudo":
		cmdr = factory.CreateSudoShell(ae.Env.StatefulEnv)
	case "su":
		cmdr = factory.CreateSuShell(ae.Env.StatefulEnv)
	case "none":
		cmdr = factory.CreateStdShell()
	default:
		err = errors.New("invalid runner configuration, ensure supported downscope is defined")
	}

	return cmdr, err
}

func nonAuthLevel(absCmdr *command.AbstractCommander, ae *executors.AbstractExecutor) command.Commander {
	factory := bash.Factory{
		AbsCmdr: absCmdr,
		Cfg:     ae.Cfg,
	}

	return factory.CreateBaseShell(ae.Auth.CIUser().HomeDir)
}

func buildEnvCmdr(ae *executors.AbstractExecutor, dir string) (command.Commander, error) {
	absCmdr := command.NewAbsCmdr(ae.Runner.RequestContext(), ae.Cfg.General(), ae.Msg)
	envC := arguments.ConcreteArgs{
		EnvCmd: &arguments.EnvCmd{
			Input: dir,
		},
	}

	return authorizationLevel(absCmdr, ae, envC)
}

func init() {
	// Establish default function used for building 'jacamar env ...' command. Flexibility will
	// be required in the future to support alternative workflows.
	envCmdr = buildEnvCmdr
	estValid = authuser.EstablishValidators
}
