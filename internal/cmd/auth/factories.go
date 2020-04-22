/*
	Add LICENSE details
*/

package auth

import (
	"fmt"
	"os"

	"gitlab.com/ecp-ci/hpc-executor/internal/authconfig"
	"gitlab.com/ecp-ci/hpc-executor/internal/authuser"
	"gitlab.com/ecp-ci/hpc-executor/internal/cmd/hpc"
	"gitlab.com/ecp-ci/hpc-executor/internal/execconfig"
	"gitlab.com/ecp-ci/hpc-executor/internal/executors"
	"gitlab.com/ecp-ci/hpc-executor/internal/runmechanisms"
	"gitlab.com/ecp-ci/hpc-executor/internal/runmechanisms/command"
)

// abstractExecutor utilizes provides command line argument, configurations, and current
// environment to generate valid authorization structure for use by the auth package.
// No ValidUser is identified as part of this process and must be initiated separately.
func (c ConcreteArgs) abstractExecutor(opt authconfig.Options) (*executors.AbstractExecutor, error) {
	env, err := hpc.ExecutorEnv((c.Config == nil))
	if err != nil {
		return nil, err
	}
	job, err := c.jobConfig(opt)
	if err != nil {
		return nil, err
	}

	return &executors.AbstractExecutor{
		Env:     env,
		Job:     job,
		Options: opt.CreateExecOptions(),
	}, nil
}

// jobConfig generates a valid struct for all stage specific job details.
func (c ConcreteArgs) jobConfig(opt authconfig.Options) (job executors.JobConfig, err error) {
	if c.Config != nil {
		eo, err := opt.GenerateExecContents()
		if err != nil {
			return job, err
		}
		job.ExecOptions = eo
	} else if c.Run != nil {
		job.Stage = c.Run.Stage
		job.ScriptPath = c.Run.Script
	}

	return
}

// authConfig depending on the current stage will either attempt to load the configuration from
// the required command line argument (--configuration) or from the custom executor's provided
// stateful environmental variables.
func (c ConcreteArgs) authConfig() (authconfig.Options, error) {
	if c.Config != nil {
		cfg, err := authconfig.LoadFile(c.Config.Configuration)
		if err != nil {
			return authconfig.Options{}, fmt.Errorf("unable to load configuration file (--configuration): %w", err)
		}
		return cfg, nil
	}

	cfgContents := os.Getenv(execconfig.EnvVariable)
	cfg, err := authconfig.LoadContents(cfgContents)
	if err != nil {
		return authconfig.Options{}, fmt.Errorf("unable to decode configuration (--configuration): %w", err)
	}
	return cfg, nil
}

// runMechanism generates the appropriate RunMechanism interface for the building and execution of commands
// based upon the executor's configuration.
func (c ConcreteArgs) runMechanism(opt authconfig.Options, valid authuser.ValidUser) (run runmechanisms.RunMechanism, err error) {
	absMech := (runmechanisms.Factory{}).Create()
	absMech.EnableManageSig()

	if opt.General.RunMechanism == "" && opt.Auth.Enabled {
		return nil, fmt.Errorf("a valid run_mechanism must be defined in order to support an authorization process")
	}

	switch opt.General.RunMechanism {
	case "setuid":
		return (command.Factory{AbsMech: absMech}).CreateSetuid(valid)
	default:
		return (command.Factory{AbsMech: absMech}).CreateStd(), nil
	}
}
