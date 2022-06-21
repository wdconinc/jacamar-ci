package jacamar

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/cmd/preparations"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors/cobalt"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors/lsf"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors/pbs"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors/shell"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors/slurm"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms/basic"
	"gitlab.com/ecp-ci/jacamar-ci/internal/usertools"
)

var (
	// Function to facilitate associated process exit.
	sysExit, buildExit, exitZero func()
)

// Start initializes the 'jacamar' application process, requires valid command arguments and
// custom executor provided context to be present.
func Start(c arguments.ConcreteArgs) {
	ctx := context.Background()
	msg := logging.NewMessenger()

	defer exitPanic(msg)

	switch {
	case c.Signal != nil:
		usertools.ManageSignal(msg, *c.Signal, sysExit, exitZero)
		return
	case c.Cleanup != nil:
		sysExit = exitZero
	}

	prep, auth := establishAbstract(ctx, c, msg)
	mngExec(auth, prep)
}

func establishAbstract(
	ctx context.Context,
	c arguments.ConcreteArgs,
	msg logging.Messenger,
) (prep preparations.Factory, auth authuser.Authorized) {
	ae, syslog, err := preparations.JobContext(c, sysExit)
	if err != nil {
		preparations.StdError(c, err.Error(), msg, sysExit)
		return
	}
	ae.Msg = msg

	prep.AbsExec = ae
	prep.Args = c
	prep.SysLog = syslog

	auth, err = prep.NewAuthorizedUser()
	if err != nil {
		preparations.StdError(c, err.Error(), msg, sysExit)
		return
	}

	cmdr, err := prep.NewCommander(ctx, auth)
	if err != nil {
		preparations.StdError(c, err.Error(), msg, sysExit)
		return
	}
	ae.Runner = basic.NewMechanism(cmdr, auth)

	return
}

func newExecutor(ae *executors.AbstractExecutor) (executors.Executor, error) {
	tar := (ae.Cfg.General()).Executor
	switch strings.TrimSpace(strings.ToLower(tar)) {
	case "shell":
		return shell.NewExecutor(ae), nil
	case "cobalt", "qsub":
		return cobalt.NewExecutor(ae)
	case "lsf", "bsub":
		return lsf.NewExecutor(ae)
	case "pbs":
		return pbs.NewExecutor(ae)
	case "slurm", "sbatch":
		return slurm.NewExecutor(ae)
	default:
		return nil, errors.New("unrecognized executor type defined in configuration")
	}
}

func mngExec(auth authuser.Authorized, prep preparations.Factory) {
	switch {
	case prep.Args.Config != nil:
		prep.ConfigExec(auth, sysExit)
	case prep.Args.Prepare != nil:
		prepareExec(prep.AbsExec, prep.Args)
	case prep.Args.Run != nil:
		exec, err := newExecutor(prep.AbsExec)
		if err != nil {
			preparations.StdError(prep.Args, err.Error(), prep.AbsExec.Msg, sysExit)
		}

		prep.AbsExec.Runner.CommandDir(auth.CIUser().ScriptDir)
		runExec(prep.AbsExec, auth, exec, prep.Args)
	case prep.Args.Cleanup != nil:
		cleanupExec(prep.AbsExec, prep.Args)
	default:
		preparations.StdError(
			prep.Args,
			"Invalid subcommand - See $ jacamar --help",
			prep.AbsExec.Msg,
			sysExit,
		)
	}
}

func prepareExec(ae *executors.AbstractExecutor, args arguments.ConcreteArgs) {
	jobMessage := ae.Cfg.General().JobMessage
	if jobMessage != "" {
		ae.Msg.Notify(jobMessage)
	}

	if err := ae.Prepare(); err != nil {
		preparations.StdError(args, err.Error(), ae.Msg, sysExit)
	}
}

func runExec(
	ae *executors.AbstractExecutor,
	auth authuser.Authorized,
	exec executors.Executor,
	c arguments.ConcreteArgs,
) {
	if err := ae.Run(exec, auth); err != nil {
		preparations.StdError(c, err.Error(), ae.Msg, buildExit)
	}
}

func cleanupExec(ae *executors.AbstractExecutor, c arguments.ConcreteArgs) {
	if err := usertools.PreCleanupVerification(ae.Env.StatefulEnv); err != nil {
		preparations.StdError(c, err.Error(), ae.Msg, sysExit)
	}

	ae.Cleanup()
}

func exitPanic(msg logging.Messenger) {
	if r := recover(); r != nil {
		msg.Error(fmt.Sprintf("Unexpected error encountered: %v", r))
		sysExit()
	}
}

func init() {
	// Initialize exit status in order to facilitate potential failures at any stage.
	sys, build := envparser.ExitCodes()

	sysExit = func() { os.Exit(sys) }
	buildExit = func() { os.Exit(build) }
	exitZero = func() { os.Exit(0) }
}
