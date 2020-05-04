// Package auth realizes the core of the hpc-executor-auth application. The core
// responsibly of this application resides in authorizing the already authenticated
// user provided by the upstream GitLab server/runner.
package auth

import (
	"fmt"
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

const (
	// TODO (paulbry) create configurable path prefix option
	application = "hpc-executor"
)

// Start initializes the hpc-executor-auth application process, requires valid command arguments and
// custom executor provided environmental variables.
func (c ConcreteArgs) Start() {
	sys, build := envparser.ExitCodes()

	absJob, err := c.abstractExecutor()
	if err != nil {
		c.logFailure(err.Error(), sys)
	}

	err = c.stageConfig(absJob)
	if err != nil {
		c.logFailure(err.Error(), sys)
	}
	absJob.Env.SysExitCode = sys
	absJob.Env.BuildExitCode = build

	if c.Config != nil {
		c.configExec(absJob)
		return
	}

	run, err := c.runMechanism(absJob.Cfg.Auth(), absJob.Auth)
	if err != nil {
		c.logFailure(err.Error(), sys)
	}
	absJob.RunMech = run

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

func (c ConcreteArgs) configExec(ae *executors.AbstractExecutor) {
	ec, err := ae.Cfg.PrepareState(false)
	if err != nil {
		c.logFailure(err.Error(), ae.Env.SysExitCode)
	}
	ae.ExecOptions = ec

	if err := ae.Config(); err != nil {
		c.logFailure(err.Error(), ae.Env.SysExitCode)
	}
}

func (c ConcreteArgs) prepareExec(ae *executors.AbstractExecutor) {
	if err := ae.RunMech.RunWithOutput(fmt.Sprintf("exec %s prepare", application)); err != nil {
		c.logFailure(err.Error(), ae.Env.SysExitCode)
	}
}

func (c ConcreteArgs) runExec(ae *executors.AbstractExecutor) {
	script := fmt.Sprintf("%s/%s.bash", ae.Auth.ScriptDir(), c.Run.Stage)
	if err := ae.RunMech.TransferFile(c.Run.Script, script, ae.Auth); err != nil {
		c.logFailure(err.Error(), ae.Env.SysExitCode)
	}

	if err := ae.RunMech.RunWithOutput(fmt.Sprintf("exec %s run %s %s", application, script, c.Run.Stage)); err != nil {
		c.logFailure(err.Error(), ae.Env.BuildExitCode)
	}
}

func (c ConcreteArgs) cleanupExec(ae *executors.AbstractExecutor) {
	if err := ae.RunMech.RunWithOutput(fmt.Sprintf("exec %s cleanup", application)); err != nil {
		c.logFailure(err.Error(), ae.Env.SysExitCode)
	}
}

func (c ConcreteArgs) logFailure(msg string, code int) {
	if c.Cleanup != nil {
		logger.Warn(msg)
	} else {
		fmt.Println(msg)
	}
	os.Exit(code)
}
