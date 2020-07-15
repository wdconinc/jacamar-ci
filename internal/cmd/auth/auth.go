// Package auth realizes the core of the jacamar-auth application. The core
// responsibly of this application resides in authorizing the already authenticated
// user provided by the upstream GitLab server/runner.
package auth

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/cmd/preparations"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command/bash"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure/authconfig"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms/basic"
)

var sysLogging bool // If logging has been enabled in the configuration.

// Start initializes the jacamar-auth application process, requires valid command arguments and
// custom executor provided environmental variables.
func Start(c arguments.ConcreteArgs) {
	ae := &executors.AbstractExecutor{
		Msg: logging.NewMessenger(),
	}
	sys, build := envparser.ExitCodes()

	if err := jobContext(ae, c); err != nil {
		preparations.StdError(c, sys, fmt.Sprintf("unable to establish system logging: %v", err), ae.Msg)
	}

	sLog, err := abstractExecutor(ae, c)
	if err != nil {
		preparations.StdError(c, sys, err.Error(), ae.Msg)
	}
	ae.Env.SysExitCode = sys
	ae.Env.BuildExitCode = build

	if c.Config != nil {
		preparations.ConfigExec(ae, c)
		return
	}

	done := make(chan struct{})
	defer close(done)

	run, err := newRunner(ae.Cfg.Auth(), ae.Auth, done)
	if err != nil {
		if sysLogging {
			sLog.Warning(err.Error())
		}
		preparations.StdError(c, ae.Env.SysExitCode, runMechError(c, err, ae.Cfg.Auth().RunMechanism).Error(), ae.Msg)
	}
	ae.Runner = run

	switch {
	case c.Prepare != nil:
		prepareExec(ae)
	case c.Run != nil:
		runExec(ae, c, sLog)
	case c.Cleanup != nil:
		cleanupExec(ae)
	default:
		preparations.StdError(c, ae.Env.SysExitCode, "Invalid subcommand - See $ jacamar-auth --help", ae.Msg)
	}
}

func prepareExec(ae *executors.AbstractExecutor) {
	cmd := jacamarCmd(ae.Cfg.Auth(), "prepare")
	if err := ae.Runner.PipeOutput(cmd); err != nil {
		os.Exit(ae.Env.SysExitCode)
	}
}

func runExec(ae *executors.AbstractExecutor, c arguments.ConcreteArgs, sLog logging.Logger) {
	script := fmt.Sprintf("%s/%s.bash", ae.Auth.ScriptDir(), c.Run.Stage)
	if err := ae.Runner.TransferFile(c.Run.Script, script, ae.Auth, ae.Msg); err != nil {
		if sysLogging {
			sLog.Warning(err.Error())
		}
		preparations.StdError(c, ae.Env.SysExitCode, strings.Join([]string{"failure to transfer script", c.Run.Script, "during stage", c.Run.Stage}, " "), ae.Msg)
	}

	cmd := jacamarCmd(ae.Cfg.Auth(), fmt.Sprintf("run %s %s", script, c.Run.Stage))
	if err := ae.Runner.PipeOutput(cmd); err != nil {
		os.Exit(ae.Env.BuildExitCode)
	}
}

func cleanupExec(ae *executors.AbstractExecutor) {
	ae.Runner.CommandDir(ae.Auth.HomeDir()) // Avoid potential issues with missing datadir.

	stdin := jacamarCmd(ae.Cfg.Auth(), "cleanup")
	if err := ae.Runner.PipeOutput(stdin); err != nil {
		os.Exit(ae.Env.SysExitCode)
	}
}

// jacamarCmd builds a valid stdin to invoke Jacamar via a defined run mechanism.
func jacamarCmd(auth configure.Auth, stage string) string {
	var b bytes.Buffer

	if auth.SourceScript != "" {
		b.WriteString(fmt.Sprintf("source %s && ", filepath.Clean(auth.SourceScript)))
	}
	b.WriteString("exec ")

	if auth.JacamarPath != "" {
		b.WriteString(filepath.Clean(strings.TrimSpace(auth.JacamarPath)))
		if !strings.HasSuffix(b.String(), "jacamar") {
			if !strings.HasSuffix(auth.JacamarPath, "/") {
				b.WriteString("/")
			}
			b.WriteString("jacamar")
		}
	} else {
		b.WriteString("jacamar")
	}

	b.WriteString(" " + stage)
	return b.String()
}

// abstractExecutor utilizes provided command line arguments, configurations, and current environment
// to populate a valid authorization structure. Admin prioritized error messages will be logged using
// identified Logger interface. This same interface is returned  upon completion but should remian
// exclusively used as part of this package. Any error message returned has been cleared for the
// CI log depending on the current stage. No Runner interface is identified during this process.
func abstractExecutor(ae *executors.AbstractExecutor, c arguments.ConcreteArgs) (sLog logging.Logger, err error) {
	if err = jobContext(ae, c); err != nil {
		return sLog, err
	}

	if ae.Cfg.Auth().Logging.Enabled {
		sysLogging = true
		sLog, err = logging.NewLogger(ae.Stage, ae.Cfg, ae.Env.RequiredEnv)
		if err != nil {
			return sLog, fmt.Errorf("failed to establish system logging: %w", err)
		}
	}

	ae.Auth, err = authuser.NewAuthorizedUser(ae.Cfg, ae.Env)
	if err != nil {
		if sysLogging {
			sLog.Warning(err.Error())
		}
		return sLog, authError(c, err, ae.Env.RequiredEnv.UserLogin)
	}

	if sysLogging {
		sLog.Info(strings.Join([]string{"GitLab user ", ae.Env.RequiredEnv.UserLogin, " authorized for job as ", ae.Auth.Username()}, ""))
	}

	return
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

func newConfigurer(c arguments.ConcreteArgs) (configure.Configurer, error) {
	if c.Config != nil {
		return authconfig.NewAuthConfig(c.Config.Configuration)
	} else if c.Cleanup != nil && c.Cleanup.Configuration != "" {
		return authconfig.NewAuthConfig(c.Cleanup.Configuration)
	}
	return authconfig.NewAuthConfig(configure.EnvVariable)
}

func newRunner(opt configure.Auth, auth authuser.Authorized, done chan struct{}) (run runmechanisms.Runner, err error) {
	absCmdr := command.NewAbsCmdr(done)
	absCmdr.EnableNotifyChild()

	tar := opt.RunMechanism
	if tar == "" && opt.Enabled {
		return nil, fmt.Errorf("invalid runner configuration, run_mechanism must be defined in order to support the authorization process")
	} else if tar == "" {
		// We should only revert to the standard (default) run_mechanism if auth is not enabled.
		tar = command.DefaultMechanism
	}

	switch tar {
	case "setuid":
		cmdr, err := (bash.Factory{AbsCmdr: absCmdr}).CreateSetuidShell(auth)
		if err != nil {
			return nil, err
		}
		return basic.NewMechanism(cmdr), nil
	case command.DefaultMechanism:
		cmdr, err := (bash.Factory{AbsCmdr: absCmdr}).CreateStdShell()
		if err != nil {
			return nil, err
		}
		return basic.NewMechanism(cmdr), nil
	default:
		return nil, errors.New("invalid runner configuration, ensure supported run_mechanism is defined")
	}
}

// authError manages any error messages generated by the authuser package to
// avoid exposing information as part of the CI process.
func authError(c arguments.ConcreteArgs, err error, username string) error {
	if c.Cleanup == nil {
		return fmt.Errorf("error encountered during user authorization, %s cannot use this runner currently", username)
	}
	return fmt.Errorf("error during NewValidUser() process, %w", err)
}

// runMechError manages any error messages generated through the process of
// create a RunMechanism interface to avoid exposing information as part of
// the CI process.
func runMechError(c arguments.ConcreteArgs, err error, mech string) error {
	if c.Cleanup == nil {
		// run_mechanism is not a required configuration.
		if mech == "" {
			mech = command.DefaultMechanism
		}
		return fmt.Errorf("error encountered while attempting to initialize %s run mechanism", mech)
	}
	return fmt.Errorf("error during runMechanism() creation, %w", err)
}
