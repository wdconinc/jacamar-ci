package hpc

import (
	"fmt"

	"gitlab.com/ecp-ci/hpc-executor/internal/authuser"
	"gitlab.com/ecp-ci/hpc-executor/internal/configure"
	"gitlab.com/ecp-ci/hpc-executor/internal/configure/execconfig"
	"gitlab.com/ecp-ci/hpc-executor/internal/envparser"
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
func (c ConcreteArgs) abstractExecutor() (*executors.AbstractExecutor, error) {
	cfg, err := c.execConfig()
	if err != nil {
		return nil, err
	}

	env, err := ExecutorEnv(true)
	if err != nil {
		return nil, err
	}

	auth, err := authuser.NewValidUser(cfg.Auth(), env)
	if err != nil {
		return nil, err
	}

	absMech := runmechanisms.NewAbsMech()
	run := (command.Factory{AbsMech: absMech}).CreateBase(auth)

	return &executors.AbstractExecutor{
		Cfg:     cfg,
		Env:     env,
		Auth:    auth,
		RunMech: run,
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

// stageConfig updates the AbstraceExecutor with valid stage specific details.
func (c ConcreteArgs) stageConfig(ae *executors.AbstractExecutor) {
	if c.Run != nil {
		ae.Stage = c.Run.Stage
		ae.ScriptPath = c.Run.Script
	}
}

func (c ConcreteArgs) execConfig() (configure.Configurer, error) {
	if c.Config != nil {
		return execconfig.NewExecConfig(c.Config.Configuration)
	}
	return execconfig.NewExecConfig(configure.EnvVariable)
}

// executor generates and returns a valid interface.
func (c ConcreteArgs) executor(ae *executors.AbstractExecutor) (executors.Executor, error) {
	switch (ae.Cfg.General()).Executor {
	case "shell":
		return shell.NewExecutor(ae), nil
	case "cobalt":
		return cobalt.NewExecutor(ae), nil
	case "lsf":
		return lsf.NewExecutor(ae), nil
	case "slurm":
		return slurm.NewExecutor(ae), nil
	default:
		return nil, fmt.Errorf("unrecognized executor type defined in configuration")
	}
}
