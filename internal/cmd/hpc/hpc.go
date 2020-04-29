package hpc

import (
	"log"
	"os"

	"gitlab.com/ecp-ci/hpc-executor/internal/arguments"
	"gitlab.com/ecp-ci/hpc-executor/internal/envparser"
	"gitlab.com/ecp-ci/hpc-executor/internal/executors"
	"gitlab.com/ecp-ci/hpc-executor/internal/logger"
)

// ConcreteArgs implements the sub-commands found in the arguments package.
type ConcreteArgs struct {
	Config  *arguments.ConfigCmd
	Prepare *arguments.PrepareCmd
	Run     *arguments.RunCmd
	Cleanup *arguments.CleanupCmd
}

// Start initializes the hpc-executor application process, requires valid command arguments and
// custom executor provided environmental variables.
func (c ConcreteArgs) Start() {
	sys, build := envparser.ExitCodes()

	absJob, err := c.abstractExecutor()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(sys)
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
		logger.Error(err.Error())
		os.Exit(sys)
	}

	switch {
	case c.Prepare != nil:
		c.prepareExec(absJob, exec)
	case c.Run != nil:
		absJob.RunMech.UpdateCmdDir(absJob.Auth.ScriptDir())
		c.runExec(absJob, exec)
	case c.Cleanup != nil:
		c.cleanupExec(absJob, exec)
	default:
		log.Fatal("HPC Executor - See $ hpc-executor --help")
	}
}

func (c ConcreteArgs) configExec(ae *executors.AbstractExecutor) {
	if err := ae.Config(); err != nil {
		logger.Error(err.Error())
		os.Exit(ae.Env.SysExitCode)
	}
}

func (c ConcreteArgs) prepareExec(ae *executors.AbstractExecutor, exec executors.Executor) {
	if err := ae.Prepare(exec); err != nil {
		logger.Error("Job prepartion stage error: %s", err.Error())
		os.Exit(ae.Env.SysExitCode)
	}
}

func (c ConcreteArgs) runExec(ae *executors.AbstractExecutor, exec executors.Executor) {
	defer os.Remove(ae.ScriptPath)

	if err := ae.Run(exec); err != nil {
		logger.Error("Job execution error during %s run stage: %s", ae.Stage, err.Error())
		os.Exit(ae.Env.BuildExitCode)
	}
}

func (c ConcreteArgs) cleanupExec(ae *executors.AbstractExecutor, exec executors.Executor) {
	if err := ae.Cleanup(exec); err != nil {
		logger.Error("Job cleanup error: %s", err.Error())
		os.Exit(ae.Env.SysExitCode)
	}
}
