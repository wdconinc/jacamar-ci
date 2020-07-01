// Package preparations realizes universal actions taken by different
// Jacamar applications / sub-commands to prepare for an upcoming
// CI job. Additionally stage specifs triggers to the appropriate
// execution layer can be mainted here. Distinctions in workflows
// should be realized in the appropriate command package.
package preparations

import (
	"fmt"
	"os"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors/cobalt"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors/lsf"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors/shell"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors/slurm"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logger"
)

// NewExecutorEnv parses the current application's environment and returns a validated ExecutorEnv
// structure. With the exception of the config stage, stateful environmental variables are
// required. Any deivation from expectation will result in a system error.
func NewExecutorEnv(stateful bool) (env envparser.ExecutorEnv, err error) {
	env, err = envparser.Fetcher(stateful)
	if err != nil {
		return envparser.ExecutorEnv{}, fmt.Errorf("unable to parse runner environment: %w", err)
	}
	return
}

// NewExecutor generates and returns a valid interface for job level CI execution.
func NewExecutor(ae *executors.AbstractExecutor) (executors.Executor, error) {
	tar := (ae.Cfg.General()).Executor
	switch strings.TrimSpace(strings.ToLower(tar)) {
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

// StageConfig realizes custom executor stage specific configuration
// not mainted through other factories. Recommend to invoke while identifying
// the job's context.
func StageConfig(ae *executors.AbstractExecutor, c arguments.ConcreteArgs) {
	switch {
	case c.Config != nil:
		ae.Stage = "config_exec"
	case c.Prepare != nil:
		ae.Stage = "prepare_exec"
	case c.Run != nil:
		ae.Stage = c.Run.Stage
		ae.ScriptPath = c.Run.Script
	case c.Cleanup != nil:
		ae.Stage = "cleanup_exec"
	}
}

// StateReq determines based upon stage if job (stateful) variables should be relied upon.
func StateReq(c arguments.ConcreteArgs) bool {
	if c.Config != nil {
		return false
	} else if c.Cleanup != nil && c.Cleanup.Configuration != "" {
		return false
	}
	return true
}

// StdError output provided message using mechanism appropriate
// to the current stage. Exits using the error code provided.
func StdError(c arguments.ConcreteArgs, code int, msg string) {
	prefix := "Error encountered during job: %s"
	if c.Run != nil || c.Prepare != nil {
		logger.Warn(prefix, msg)
	} else {
		logger.Stderr(prefix, msg)
	}

	if c.Cleanup != nil {
		// TODO (paulbry) establish workflow to capture cleanup failures.
		os.Exit(0)
	}
	os.Exit(code)
}

// ConfigExec realizes the final prepartions and execution of the config_exec stage. Fully
// prepared AbstractExecutor is required. The current configuration will be
// downscoped in preparation for Jacamar user phases with the exception of configuration.
func ConfigExec(ae *executors.AbstractExecutor, c arguments.ConcreteArgs) {
	req := true
	if c.Config != nil {
		req = false
	}

	ec, err := ae.Cfg.PrepareState(req)
	if err != nil {
		StdError(c, ae.Env.SysExitCode, "unable to PreapseState for specified configuration (--configuration), please verify encoding")
	}
	os.Setenv(configure.EnvVariable, ec)
	ae.ExecOptions = ec

	if err := ae.Config(); err != nil {
		StdError(c, ae.Env.SysExitCode, err.Error())
	}
}
