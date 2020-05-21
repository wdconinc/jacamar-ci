package hpc

import (
	"os"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logger"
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

	done := make(chan bool)
	defer close(done)

	absJob, err := c.abstractExecutor(done)
	if err != nil {
		c.logFailure(sys, err.Error())
	}

	c.stageConfig(absJob)
	absJob.Env.SysExitCode = sys
	absJob.Env.BuildExitCode = build

	if c.Config != nil {
		c.configExec(absJob)
		return
	}

	exec, err := c.executor(absJob)
	if err != nil {
		c.logFailure(sys, err.Error())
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
		c.logFailure(sys, "Invalid subcommand - See $ jacamar --help")

	}
}

func (c ConcreteArgs) configExec(ae *executors.AbstractExecutor) {
	if err := ae.Config(); err != nil {
		c.logFailure(ae.Env.SysExitCode, err.Error())
	}
}

func (c ConcreteArgs) prepareExec(ae *executors.AbstractExecutor, exec executors.Executor) {
	if err := ae.Prepare(exec); err != nil {
		c.logFailure(ae.Env.SysExitCode, "Job prepartion stage error: %s", err.Error())
	}
}

func (c ConcreteArgs) runExec(ae *executors.AbstractExecutor, exec executors.Executor) {
	defer os.Remove(ae.ScriptPath)

	if err := ae.Run(exec); err != nil {
		c.logFailure(ae.Env.SysExitCode, "Job execution error during %s run stage: %s", ae.Stage, err.Error())
	}
}

func (c ConcreteArgs) cleanupExec(ae *executors.AbstractExecutor, exec executors.Executor) {
	if err := ae.Cleanup(exec); err != nil {
		c.logFailure(ae.Env.SysExitCode, "Job cleanup error: %s", err.Error())
	}
}

func (c ConcreteArgs) logFailure(code int, msg string, a ...interface{}) {
	if c.Run != nil || c.Prepare != nil {
		logger.Warn(msg, a)
	} else {
		logger.Stderr(msg, a)
	}
	os.Exit(code)
}
