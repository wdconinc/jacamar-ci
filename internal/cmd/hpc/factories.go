/*
	Add LICENSE details
*/

package hpc

import (
	"fmt"
	"os"

	"gitlab.com/ecp-ci/hpc-executor/internal/authuser"
	"gitlab.com/ecp-ci/hpc-executor/internal/envparser"
	"gitlab.com/ecp-ci/hpc-executor/internal/execconfig"
	"gitlab.com/ecp-ci/hpc-executor/internal/executors"
	"gitlab.com/ecp-ci/hpc-executor/internal/executors/cobalt"
	"gitlab.com/ecp-ci/hpc-executor/internal/executors/lsf"
	"gitlab.com/ecp-ci/hpc-executor/internal/executors/shell"
	"gitlab.com/ecp-ci/hpc-executor/internal/executors/slurm"
	"gitlab.com/ecp-ci/hpc-executor/internal/runmechanisms"
	"gitlab.com/ecp-ci/hpc-executor/internal/runmechanisms/command"
)

// create utilizes provides command line argument, configurations, and current environment
// to generate valid authorization structure for use by the auth package.
func (c ConcreteArgs) abstractExecutor(opt execconfig.Options) (*executors.AbstractExecutor, error) {
	env, err := ExecutorEnv(true)
	if err != nil {
		return nil, err
	}

	job := c.jobConfig()

	valid, err := authuser.ProcessFromState(env.StatefulEnv)
	if err != nil {
		return nil, err
	}

	run := (command.Factory{AbsMech: runmechanisms.AbstractMechanism{}}).CreateBase(valid)

	return &executors.AbstractExecutor{
		Env:     env,
		Job:     job,
		Options: opt,
		RunMech: run,
		Valid:   valid,
	}, nil
}

// ExecutorEnv parses the current application's environment and returns a validated ExecutorEnv
// structure. With the exception of the config stage, stateful environmental variables are
// required. Any deivation from expectation will result in a system error.
func ExecutorEnv(stateful bool) (env envparser.ExecutorEnv, err error) {
	env, err = envparser.Fetcher(stateful)
	if err != nil {
		return envparser.ExecutorEnv{}, fmt.Errorf("failure to load environment provided by custom executor, %w", err)
	}
	return
}

// jobConfig generates a valid struct for stage specific details.
func (c ConcreteArgs) jobConfig() (job executors.JobConfig) {
	if c.Run != nil {
		job.Stage = c.Run.Stage
		job.ScriptPath = c.Run.Script
	}
	return
}

// execConfig will attempt to load the configuration from the custom executor's provided
// stateful environmental variables.
func (c ConcreteArgs) execConfig() (execconfig.Options, error) {
	cfgContents := os.Getenv(execconfig.EnvVariable)
	cfg, err := execconfig.LoadContents(cfgContents)
	if err != nil {
		return execconfig.Options{}, fmt.Errorf("unable to decode configuration (--configuration): %w", err)
	}
	return cfg, nil
}

// executor generates and returns a valid interface.
func (c ConcreteArgs) executor(absExec *executors.AbstractExecutor) (executors.Executor, error) {
	switch absExec.Options.General.Executor {
	case "shell":
		return (&shell.Factory{}).Create(absExec)
	case "cobalt":
		return (&cobalt.Factory{}).Create(absExec)
	case "lsf":
		return (&lsf.Factory{}).Create(absExec)
	case "slurm":
		return (&slurm.Factory{}).Create(absExec)
	default:
		return nil, fmt.Errorf("unrecognized executor type defined in configuration")
	}
}
