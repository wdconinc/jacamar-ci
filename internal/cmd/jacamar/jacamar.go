package jacamar

import (
	"fmt"
	"os"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/cmd/preparations"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command/bash"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure/authconfig"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure/execconfig"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms/basic"
	"gitlab.com/ecp-ci/jacamar-ci/internal/usertools"
)

// Start initializes the jacamar-ci application process, requires valid command arguments and
// custom executor provided environmental variables to be present.
func Start(c arguments.ConcreteArgs) {
	sys, build := envparser.ExitCodes()
	msg := logging.NewMessenger()

	done := make(chan struct{})
	defer close(done)

	ae, err := abstractExecutor(c, done)
	if err != nil {
		preparations.StdError(c, sys, err.Error(), msg)
	}
	ae.Env.SysExitCode = sys
	ae.Env.BuildExitCode = build
	ae.Msg = msg

	if c.Config != nil {
		preparations.ConfigExec(ae, c)
		return
	}

	exec, err := preparations.NewExecutor(ae)
	if err != nil {
		preparations.StdError(c, sys, err.Error(), msg)
	}

	switch {
	case c.Prepare != nil:
		prepareExec(ae, exec, c)
	case c.Run != nil:
		ae.Runner.CommandDir(ae.Auth.ScriptDir())
		runExec(ae, exec, c)
	case c.Cleanup != nil:
		cleanupExec(ae, exec, c)
	default:
		preparations.StdError(c, sys, "Invalid subcommand - See $ jacamar --help", ae.Msg)
	}
}

func prepareExec(ae *executors.AbstractExecutor, exec executors.Executor, c arguments.ConcreteArgs) {
	if err := ae.Prepare(exec); err != nil {
		preparations.StdError(c, ae.Env.SysExitCode, err.Error(), ae.Msg)
	}
}

func runExec(ae *executors.AbstractExecutor, exec executors.Executor, c arguments.ConcreteArgs) {
	defer os.Remove(ae.ScriptPath)

	if err := ae.Run(exec); err != nil {
		preparations.StdError(c, ae.Env.SysExitCode, err.Error(), ae.Msg)
	}
}

func cleanupExec(ae *executors.AbstractExecutor, exec executors.Executor, c arguments.ConcreteArgs) {
	if err := usertools.PreCleanupVerification(ae.Auth); err != nil {
		preparations.StdError(c, ae.Env.SysExitCode, err.Error(), ae.Msg)
	}

	if err := ae.Cleanup(exec); err != nil {
		// Cleanup only fails when the executor's specific cleanup phase fail, any other
		// job failure that is inadvertently caught by this stage has already been correctly
		// reported.
		ae.Msg.Stderr("Job cleanup error: %s", err.Error())
		os.Exit(ae.Env.SysExitCode)
	}
}

// abstractExecutor utilizes provided command line arguments, configurations, and current environment
// to populate a valid authorization structure.
func abstractExecutor(c arguments.ConcreteArgs, done chan struct{}) (*executors.AbstractExecutor, error) {
	ae := &executors.AbstractExecutor{}
	err := jobContext(ae, c)
	if err != nil {
		return nil, err
	}

	ae.Auth, err = authuser.NewAuthorizedUser(ae.Cfg, ae.Env)
	if err != nil {
		return nil, err
	}

	ae.Runner, err = newRunner(ae.Auth, done)
	return ae, err
}

// jobContext updates the AbstractExecutor struct with available context provided by
// the custom executor.
func jobContext(ae *executors.AbstractExecutor, c arguments.ConcreteArgs) (err error) {
	ae.Cfg, err = newConfigurer(c)
	if err != nil {
		return fmt.Errorf("unable to load configuration file (--configuration): %w", err)
	}

	ae.Env, err = preparations.NewExecutorEnv(preparations.StateReq(c))
	if err != nil {
		return err
	}

	preparations.StageConfig(ae, c)

	return nil
}

// newConfigurer generates and returns a valid interface for job level CI execution.
func newConfigurer(c arguments.ConcreteArgs) (configure.Configurer, error) {
	if c.Config != nil {
		return authconfig.NewAuthConfig(c.Config.Configuration)
	} else if c.Cleanup != nil && c.Cleanup.Configuration != "" {
		return authconfig.NewAuthConfig(c.Cleanup.Configuration)
	}
	return execconfig.NewExecConfig(configure.EnvVariable)
}

// newRunner generates and returns a valid interface for job level CI execution.
func newRunner(auth authuser.Authorized, done chan struct{}) (runmechanisms.Runner, error) {
	absCmdr := command.NewAbsCmdr(done)
	cmdr, err := (bash.Factory{AbsCmdr: absCmdr}).CreateBaseShell(auth)
	if err != nil {
		return nil, err
	}
	return basic.NewMechanism(cmdr), nil
}
