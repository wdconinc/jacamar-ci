// Package auth realizes the core of the jacamar-auth application. The core
// responsibly of this application resides in authorizing the already authenticated
// user provided by the upstream GitLab server/runner.
package auth

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/brokercomms"
	"gitlab.com/ecp-ci/jacamar-ci/internal/cmd/preparations"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command/bash"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms/basic"
)

var (
	// Function to facilitate associated process exit.
	sysExit, buildExit, cleanupExit func()
	// System logger interface for use anywhere in Auth package.
	sLog logging.Logger
)

// Start initializes the jacamar-auth application process, requires valid command arguments and
// custom executor provided environmental variables.
func Start(c arguments.ConcreteArgs) {
	msg := logging.NewMessenger()

	// Close any Commander related GoRoutines.
	done := make(chan struct{})
	defer close(done)

	ae := establishAbstract(c, msg, done)

	switch {
	case c.Config != nil:
		preparations.ConfigExec(ae, c, sysExit)
	case c.Prepare != nil:
		prepareExec(ae)
	case c.Run != nil:
		runExec(ae, c, sLog)
	case c.Cleanup != nil:
		cleanupExec(ae)
	default:
		preparations.StdError(c, "Invalid subcommand - See $ jacamar-auth --help", ae.Msg, sysExit)
	}
}

func establishAbstract(c arguments.ConcreteArgs, msg logging.Messenger, done chan struct{}) (ae *executors.AbstractExecutor) {
	var err error

	ae, sLog, err = preparations.JobContext(c, sysExit)
	if err != nil {
		jobCtxError(c, msg, err)
		return
	}

	ae.Msg = msg

	err = preparations.NewAuthorizedUser(ae, sLog)
	if err != nil {
		authError(c, ae.Msg, err)
		return
	}

	if ae.Cfg.Auth().Broker.Enabled {
		err = brokerService(ae, c, sLog)
		if err != nil {
			brokerError(c, ae.Msg, err)
			return
		}
	}

	run, err := newRunner(ae, done)
	if err != nil {
		sLog.Warning(err.Error())
		runMechError(c, ae.Msg, err)
		return
	}
	ae.Runner = run

	return ae
}

// brokerService updates an AbstractExecutor (just before a Runner is identified)
// to establish and potentially override context relating to sensitive tokens
// in order to realize a configured broker service.
func brokerService(ae *executors.AbstractExecutor, c arguments.ConcreteArgs, sLog logging.Logger) error {
	if c.Config != nil {
		reg, err := brokercomms.NewJob(ae.Cfg.Auth().Broker, ae.Env.RequiredEnv, ae.Auth.Username(), sLog)
		if err != nil {
			sLog.Error(fmt.Sprintf("Failed to establish NewJob for broker service: %v", err))
			return err
		}

		if err := reg.PostJWT(); err != nil {
			sLog.Error(fmt.Sprintf("Failed to establish NewJob for broker service: %v", err))
			return err
		}

		ae.Env.RequiredEnv.JobToken = reg.JacamarJWT()
		ae.Env.StatefulEnv.JacamarJWT = reg.JacamarJWT()
	} else {
		ae.Env.RequiredEnv.JobToken = ae.Env.StatefulEnv.JacamarJWT
	}

	return nil
}

func newRunner(ae *executors.AbstractExecutor, done chan struct{}) (run runmechanisms.Runner, err error) {
	absCmdr := command.NewAbsCmdr(done)
	absCmdr.EnableNotifyChild()

	opt := ae.Cfg.Auth()

	tar := opt.Downscope
	if tar == "" && opt.Enabled {
		return nil, fmt.Errorf("invalid runner configuration, downscope must be defined in order to support the authorization process")
	} else if tar == "" {
		// We should only revert to the standard (default) downscope if auth is not enabled.
		tar = command.DefaultMechanism
	}

	switch tar {
	case "setuid":
		cmdr, err := (bash.Factory{AbsCmdr: absCmdr}).CreateSetuidShell(ae.Auth, opt.Broker.Enabled, ae.Env.StatefulEnv)
		if err != nil {
			return nil, err
		}
		return basic.NewMechanism(cmdr, ae.Auth), nil
	case command.DefaultMechanism:
		cmdr, err := (bash.Factory{AbsCmdr: absCmdr}).CreateStdShell()
		if err != nil {
			return nil, err
		}
		return basic.NewMechanism(cmdr, ae.Auth), nil
	default:
		return nil, errors.New("invalid runner configuration, ensure supported downscope is defined")
	}
}

func prepareExec(ae *executors.AbstractExecutor) {
	cmd := jacamarCmd(ae.Cfg.Auth(), "prepare")
	if err := ae.Runner.PipeOutput(cmd); err != nil {
		sLog.Debug(fmt.Sprintf("Error encountered executing prepare_exec: %s", err.Error()))
		sysExit()
	}
}

func runExec(ae *executors.AbstractExecutor, c arguments.ConcreteArgs, sLog logging.Logger) {
	if err := ae.Runner.TransferScript(c.Run.Script, c.Run.Stage, ae.Env, ae.Cfg.Auth()); err != nil {
		sLog.Warning(fmt.Sprintf("Failed to transfer runner job script: %s", err.Error()))
		preparations.StdError(c, strings.Join([]string{"failure to transfer script", c.Run.Script, "during stage", c.Run.Stage}, " "), ae.Msg, sysExit)
	}

	cmd := jacamarCmd(ae.Cfg.Auth(), fmt.Sprintf("run env-script %s", c.Run.Stage))
	if err := ae.Runner.PipeOutput(cmd); err != nil {
		sLog.Debug(strings.Join([]string{"Error encountered executing Jacamar command (", cmd, ") during run_exec: ", err.Error()}, ""))
		buildExit()
	}
}

func cleanupExec(ae *executors.AbstractExecutor) {
	ae.Runner.CommandDir(ae.Auth.HomeDir()) // Avoid potential issues with missing datadir.

	stdin := jacamarCmd(ae.Cfg.Auth(), "cleanup")
	if err := ae.Runner.PipeOutput(stdin); err != nil {
		sLog.Debug(fmt.Sprintf("Error encountered executing cleanup_exec: %s", err.Error()))
		sysExit()
	}
}

func init() {
	// Initialize exit status requirements in order to facilitate potential
	// failures at any stage of initlation.
	sys, build := envparser.ExitCodes()
	sysExit = func() { os.Exit(sys) }
	buildExit = func() { os.Exit(build) }

	// Never fail Cleanup_Exec (at the  moment)
	cleanupExit = func() { os.Exit(0) }
}
