/*
	Package auth realizes the core of the hpc-executor-auth application. The core
	responsibly of this application resides in authorizing the already authenticated
	user provided by the upstream GitLab server/runner.
*/

package auth

import (
	"fmt"
	"log"
	"os"

	"gitlab.com/ecp-ci/hpc-executor/internal/arguments"
	"gitlab.com/ecp-ci/hpc-executor/internal/authconfig"
	"gitlab.com/ecp-ci/hpc-executor/internal/authuser"
	"gitlab.com/ecp-ci/hpc-executor/internal/envparser"
	"gitlab.com/ecp-ci/hpc-executor/internal/executors"
	"gitlab.com/ecp-ci/hpc-executor/internal/logger"
)

type ConcreteArgs struct {
	Config  *arguments.ConfigCmd
	Prepare *arguments.PrepareCmd
	Run     *arguments.RunCmd
	Cleanup *arguments.CleanupCmd
}

const (
	// TODO (paulbry) create configurable path prefix option
	application = "hpc-executor"
)

func (c ConcreteArgs) Start() {
	sys, build := envparser.ExitCodes()

	opt, err := c.authConfig()
	if err != nil {
		logger.LogError(err.Error())
		os.Exit(sys)
	}

	absJob, err := c.abstractExecutor(opt)
	if err != nil {
		logger.LogError(err.Error())
		os.Exit(sys)
	}
	absJob.Env.SysExitCode = sys
	absJob.Env.BuildExitCode = build

	if c.Config != nil {
		c.configExec(absJob, opt)
		return
	}

	valid, err := authuser.ProcessFromState(absJob.Env.StatefulEnv)
	if err != nil {
		logger.LogError(err.Error())
		os.Exit(sys)
	}

	run, err := c.runMechanism(opt, valid)
	if err != nil {
		logger.LogError(err.Error())
		os.Exit(sys)
	}

	absJob.RunMech = run
	absJob.Valid = valid

	switch {
	case c.Prepare != nil:
		c.prepareExec(absJob)
	case c.Run != nil:
		c.runExec(absJob)
	case c.Cleanup != nil:
		c.cleanupExec(absJob)
	default:
		log.Fatal("HPC Executor - See $ hpc-executor-auth --help")
	}
}

func (c ConcreteArgs) configExec(absJob *executors.AbstractExecutor, opt authconfig.Options) {
	valid, err := authuser.ProcessFlow(opt, absJob.Env)
	if err != nil {
		logger.LogError(err.Error())
		os.Exit(absJob.Env.SysExitCode)
	}
	absJob.Valid = valid

	if err = absJob.Config(); err != nil {
		logger.LogError(err.Error())
		os.Exit(absJob.Env.SysExitCode)
	}
}

func (c ConcreteArgs) prepareExec(absJob *executors.AbstractExecutor) {
	if err := absJob.RunMech.RunWithOutput(fmt.Sprintf("exec %s prepare", application)); err != nil {
		logger.LogError(err.Error())
		os.Exit(absJob.Env.SysExitCode)
	}
}

func (c ConcreteArgs) runExec(absJob *executors.AbstractExecutor) {
	script := fmt.Sprintf("%s/%s.bash", absJob.Valid.ScriptDir, c.Run.Stage)
	if err := absJob.RunMech.TransferFile(c.Run.Script, script, absJob.Valid); err != nil {
		logger.LogError(err.Error())
		os.Exit(absJob.Env.SysExitCode)
	}

	if err := absJob.RunMech.RunWithOutput(fmt.Sprintf("exec %s run %s %s", application, script, c.Run.Stage)); err != nil {
		logger.LogError(err.Error())
		os.Exit(absJob.Env.BuildExitCode)
	}
}

func (c ConcreteArgs) cleanupExec(absJob *executors.AbstractExecutor) {
	if err := absJob.RunMech.RunWithOutput(fmt.Sprintf("exec %s cleanup", application)); err != nil {
		logger.LogError(err.Error())
		os.Exit(absJob.Env.SysExitCode)

	}
}
