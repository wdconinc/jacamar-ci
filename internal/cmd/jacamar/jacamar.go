package jacamar

import (
	"errors"
	"os"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/cmd/preparations"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command/bash"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors/cobalt"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors/lsf"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors/shell"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors/slurm"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms/basic"
	"gitlab.com/ecp-ci/jacamar-ci/internal/usertools"
	"gitlab.com/ecp-ci/jacamar-ci/internal/utils"
)

var (
	// Function to facilitate associated process exit.
	sysExit, buildExit func()
)

// Start initializes the jacamar-ci application process, requires valid command arguments and
// custom executor provided environmental variables to be present.
func Start(c arguments.ConcreteArgs) {
	utilsSupport(c)

	msg := logging.NewMessenger()

	done := make(chan struct{})
	defer close(done)

	if c.Cleanup != nil {
		sysExit = func() { os.Exit(0) }
	}

	ae := establishAbstract(c, msg, done)

	if c.Config != nil {
		preparations.ConfigExec(ae, c, nil, sysExit)
		return
	}

	exec, err := NewExecutor(ae)
	if err != nil {
		preparations.StdError(c, err.Error(), msg, sysExit)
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
		preparations.StdError(c, "Invalid subcommand - See $ jacamar --help", ae.Msg, sysExit)
	}
}

func establishAbstract(
	c arguments.ConcreteArgs,
	msg logging.Messenger,
	done chan struct{},
) (ae *executors.AbstractExecutor) {
	ae, sLog, err := preparations.JobContext(c, sysExit)
	if err != nil {
		preparations.StdError(c, err.Error(), msg, sysExit)
		return nil
	}

	ae.Msg = msg

	err = preparations.NewAuthorizedUser(ae, sLog, false)
	if err != nil {
		preparations.StdError(c, err.Error(), msg, sysExit)
		return nil
	}

	run, err := newRunner(ae, done)
	if err != nil {
		preparations.StdError(c, err.Error(), msg, sysExit)
		return nil
	}
	ae.Runner = run

	return ae
}

func prepareExec(
	ae *executors.AbstractExecutor,
	exec executors.Executor,
	c arguments.ConcreteArgs,
) {
	if err := ae.Prepare(exec); err != nil {
		preparations.StdError(c, err.Error(), ae.Msg, sysExit)
	}
}

func runExec(
	ae *executors.AbstractExecutor,
	exec executors.Executor,
	c arguments.ConcreteArgs,
) {
	if err := ae.Run(exec); err != nil {
		preparations.StdError(c, err.Error(), ae.Msg, buildExit)
	}
}

func cleanupExec(
	ae *executors.AbstractExecutor,
	exec executors.Executor,
	c arguments.ConcreteArgs,
) {
	if err := usertools.PreCleanupVerification(ae.Auth); err != nil {
		preparations.StdError(c, err.Error(), ae.Msg, sysExit)
	}

	if err := ae.Cleanup(exec); err != nil {
		// Cleanup only fails when the executor's specific cleanup phase fail, any other
		// job failure that is inadvertently caught by this stage has already been correctly
		// reported.
		ae.Msg.Stderr("Job cleanup error: %s", err.Error())
		sysExit()
	}
}

// newRunner generates and returns a valid interface for job level CI execution.
func newRunner(ae *executors.AbstractExecutor, done chan struct{}) (runmechanisms.Runner, error) {
	absCmdr := command.NewAbsCmdr(ae.Cfg.General(), ae.Msg, done)
	cmdr, err := (bash.Factory{AbsCmdr: absCmdr}).CreateBaseShell(ae.Auth)
	if err != nil {
		return nil, err
	}
	return basic.NewMechanism(cmdr, ae.Auth), nil
}

// NewExecutor generates and returns a valid interface for job level CI execution.
func NewExecutor(ae *executors.AbstractExecutor) (executors.Executor, error) {
	tar := (ae.Cfg.General()).Executor
	switch strings.TrimSpace(strings.ToLower(tar)) {
	case "shell":
		return shell.NewExecutor(ae), nil
	case "cobalt", "qsub":
		return cobalt.NewExecutor(ae), nil
	case "lsf", "bsub":
		return lsf.NewExecutor(ae), nil
	case "slurm", "sbatch":
		return slurm.NewExecutor(ae), nil
	default:
		return nil, errors.New("unrecognized executor type defined in configuration")
	}
}

// utilsSupport hand off command process if utils focused subcommand invoked.
func utilsSupport(c arguments.ConcreteArgs) {
	if c.Translate != nil || c.Register != nil {
		utils.Run(c)
	}
}

func init() {
	// Initialize exit status in order to facilitate potential failures at any stage.
	sys, build := envparser.ExitCodes()
	sysExit = func() { os.Exit(sys) }
	buildExit = func() { os.Exit(build) }
}
