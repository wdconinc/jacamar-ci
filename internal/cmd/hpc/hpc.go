/*
	Add LICENSE details

	Package hpc ???
	TODO (paulbry) rename to align with project
	TODO (paulbry) document
*/

package hpc

import (
	"log"
	"os"

	"gitlab.com/ecp-ci/hpc-executor/internal/arguments"
	"gitlab.com/ecp-ci/hpc-executor/internal/envparser"
	"gitlab.com/ecp-ci/hpc-executor/internal/executors"
	"gitlab.com/ecp-ci/hpc-executor/internal/logger"
)

type ConcreteArgs struct {
	Prepare *arguments.PrepareCmd
	Run     *arguments.RunCmd
	Cleanup *arguments.CleanupCmd
}

func (c ConcreteArgs) Start() {
	sys, build := envparser.ExitCodes()

	opt, err := c.execConfig()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(sys)
	}

	absJob, err := c.abstractExecutor(opt)
	if err != nil {
		logger.LogError(err.Error())
		os.Exit(sys)
	}
	absJob.Env.SysExitCode = sys
	absJob.Env.BuildExitCode = build

	absJob.RunMech.UpdateCmdDir(absJob.Valid.ScriptDir)

	exec, err := c.executor(absJob)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(sys)
	}

	switch {
	case c.Prepare != nil:
		c.prepareExec(absJob, exec)
	case c.Run != nil:
		c.runExec(absJob, exec)
	case c.Cleanup != nil:
		c.cleanupExec(absJob, exec)
	default:
		log.Fatal("HPC Executor - See $ hpc-executor --help")
	}
}

func (c ConcreteArgs) prepareExec(absExec *executors.AbstractExecutor, exec executors.Executor) {
	if err := absExec.Prepare(exec); err != nil {
		logger.Error("Job prepartion stage error: %s", err.Error())
		os.Exit(absExec.Env.SysExitCode)
	}
}

func (c ConcreteArgs) runExec(absExec *executors.AbstractExecutor, exec executors.Executor) {
	defer os.Remove(absExec.Job.ScriptPath)

	if err := absExec.Run(exec); err != nil {
		logger.Error("Job execution error during %s run stage: %s", absExec.Job.Stage, err.Error())
		os.Exit(absExec.Env.BuildExitCode)
	}
}

func (c ConcreteArgs) cleanupExec(absExec *executors.AbstractExecutor, exec executors.Executor) {
	if err := absExec.Cleanup(exec); err != nil {
		logger.Error("Job cleanup error: %s", err.Error())
		os.Exit(absExec.Env.SysExitCode)
	}
}
