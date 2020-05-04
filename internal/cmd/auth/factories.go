package auth

import (
	"fmt"
	"os"

	"gitlab.com/ecp-ci/hpc-executor/internal/authuser"
	"gitlab.com/ecp-ci/hpc-executor/internal/cmd/hpc"
	"gitlab.com/ecp-ci/hpc-executor/internal/configure"
	"gitlab.com/ecp-ci/hpc-executor/internal/configure/authconfig"
	"gitlab.com/ecp-ci/hpc-executor/internal/executors"
	"gitlab.com/ecp-ci/hpc-executor/internal/runmechanisms"
	"gitlab.com/ecp-ci/hpc-executor/internal/runmechanisms/command"
)

// abstractExecutor utilizes provides command line argument, configurations, and current
// environment to generate valid authorization structure for use by the auth package.
// No ValidUser is identified as part of this process and must be initiated separately.
func (c ConcreteArgs) abstractExecutor() (*executors.AbstractExecutor, error) {
	cfg, err := c.authConfig()
	if err != nil {
		return nil, err
	}

	env, err := hpc.ExecutorEnv((c.Config == nil))
	if err != nil {
		return nil, err
	}

	auth, err := authuser.NewValidUser(cfg.Auth(), env)
	if err != nil {
		return nil, err
	}

	return &executors.AbstractExecutor{
		Cfg:  cfg,
		Env:  env,
		Auth: auth,
	}, nil
}

func (c ConcreteArgs) authConfig() (configure.Configurer, error) {
	if c.Config != nil {
		return authconfig.NewAuthConfig(c.Config.Configuration)
	}
	return authconfig.NewAuthConfig(configure.EnvVariable)
}

func (c ConcreteArgs) stageConfig(ae *executors.AbstractExecutor) error {
	// Downscope state
	state, err := ae.Cfg.PrepareState(true)
	if err != nil {
		return err
	}
	os.Setenv(configure.EnvVariable, state)

	if c.Run != nil {
		ae.Stage = c.Run.Stage
		ae.ScriptPath = c.Run.Script
	}

	return nil
}

func (c ConcreteArgs) runMechanism(opt configure.Auth, auth authuser.Authorized) (run runmechanisms.RunMechanism, err error) {
	absMech := runmechanisms.NewAbsMech()
	absMech.EnableManageSig()

	if opt.RunMechanism == "" && opt.Enabled {
		return nil, fmt.Errorf("a valid run_mechanism must be defined in order to support the authorization process")
	}

	switch opt.RunMechanism {
	case "setuid":
		return (command.Factory{AbsMech: absMech}).CreateSetuid(auth)
	case "sudo":
		return (command.Factory{AbsMech: absMech}).CreateSudo(auth)
	default:
		return (command.Factory{AbsMech: absMech}).CreateStd(), nil
	}
}
