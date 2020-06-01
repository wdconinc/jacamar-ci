package jacamar

import (
	"os"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logger"
	"gitlab.com/ecp-ci/jacamar-ci/internal/usertools"
)

// ConcreteArgs implements the sub-commands found in the arguments package.
type ConcreteArgs struct {
	Config  *arguments.ConfigCmd
	Prepare *arguments.PrepareCmd
	Run     *arguments.RunCmd
	Cleanup *arguments.CleanupCmd
}

// Start initializes the jacamar-ci application process, requires valid command arguments and
// custom executor provided environmental variables.
func (c ConcreteArgs) Start() {
	sys, build := envparser.ExitCodes()

	done := make(chan struct{})
	defer close(done)

	absJob, err := c.abstractExecutor(done)
	if err != nil {
		c.logError(sys, err.Error())
	}

	c.stageConfig(absJob)
	absJob.Env.SysExitCode = sys
	absJob.Env.BuildExitCode = build

	if c.Config != nil {
		c.configExec(absJob)
		return
	}

	exec, err := c.newExecutor(absJob)
	if err != nil {
		c.logError(sys, err.Error())
	}

	switch {
	case c.Prepare != nil:
		c.prepareExec(absJob, exec)
	case c.Run != nil:
		absJob.Runner.CommandDir(absJob.Auth.ScriptDir())
		c.runExec(absJob, exec)
	case c.Cleanup != nil:
		c.cleanupExec(absJob, exec)
	default:
		c.logError(sys, "Invalid subcommand - See $ jacamar --help")

	}
}

func (c ConcreteArgs) configExec(ae *executors.AbstractExecutor) {
	ec, err := ae.Cfg.PrepareState(false)
	if err != nil {
		c.logError(ae.Env.SysExitCode, err.Error())
	}
	ae.ExecOptions = ec

	if err := ae.Config(); err != nil {
		c.logError(ae.Env.SysExitCode, err.Error())
	}
}

func (c ConcreteArgs) prepareExec(ae *executors.AbstractExecutor, exec executors.Executor) {
	if err := ae.Prepare(exec); err != nil {
		c.logError(ae.Env.SysExitCode, err.Error())
	}
}

func (c ConcreteArgs) runExec(ae *executors.AbstractExecutor, exec executors.Executor) {
	defer os.Remove(ae.ScriptPath)

	if err := ae.Run(exec); err != nil {
		c.logError(ae.Env.SysExitCode, err.Error())
	}
}

func (c ConcreteArgs) cleanupExec(ae *executors.AbstractExecutor, exec executors.Executor) {
	if err := usertools.PreCleanupVerification(ae.Auth); err != nil {
		c.logError(ae.Env.SysExitCode, err.Error())
	}

	if err := ae.Cleanup(exec); err != nil {
		// Cleanup only fails when the executor's specific cleanup phase fail, any other
		// job failure that is inadvertently caught by this stage has already been correctly
		// reported.
		logger.Stderr("Job cleanup error: %s", err.Error())
		os.Exit(ae.Env.SysExitCode)
	}
}

func (c ConcreteArgs) logError(code int, msg string) {
	if c.Run != nil || c.Prepare != nil {
		logger.Warn("Error encountered during job: %s", msg)
	} else {
		logger.Stderr("Error encountered during job: %s", msg)
	}

	if c.Cleanup != nil {
		os.Exit(0)
	}
	os.Exit(code)
}
