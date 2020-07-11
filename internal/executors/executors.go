// Package executors manages global aspects of the CI job before final responsibility
// for execution is handed over to the specified interface.
package executors

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
	"gitlab.com/ecp-ci/jacamar-ci/internal/usertools"
)

// Executor is the interface that manages the runnable operations associated with the GitLab Runner's
// custom-executor. Realization of this interfaces requires execution of the implemented stages, further
// documented online (https://docs.gitlab.com/runner/executors/custom.html). Each stage will be called
// at least once, with the Run occurring multiple time for each generated script.
type Executor interface {
	// Prepare implements the runner's associated stage (prepare_exec). This should focus on preparing
	// the system(s) for running scripts that will be provided in subsequent stages. Some executors
	// will not preform any actions during prepartions and rely on global preparations made by the executor.
	Prepare() error
	// Run implements the runner's associated stage (run_exec). It is invoked multiple times, once for
	// each sub-stage. The sub-stage name and target script for execution can be provided in the
	// executor.JobConfig structure.
	Run() error
	// Cleanup implements the runner's associated stage (cleanup_exec). It will be the final stage
	// executed even if one of the previous stages failed. Some executors will not preform any actions
	// during cleanup.
	Cleanup() error
}

// AbstractExecutor organizes all aspects of job execution regardless of the target executor interface that
// may ultimately be used and is dependent on the configuration a runner admin has specified. The assignments to
// some variables is directly related to the stage the executor is launched. Additionally, the existence of
// every possible interface is done to ensure that executors, regardless of type, are provided with a
// complete set of tools to realize their requirements.
type AbstractExecutor struct {
	Auth        authuser.Authorized
	Cfg         configure.Configurer
	Env         envparser.ExecutorEnv
	Runner      runmechanisms.Runner
	Msg         logging.Messenger
	Stage       string // Name of the (sub)stage during run_exec currently being run.
	ScriptPath  string // Path to the generated script during run_exec.
	ExecOptions string // Contents of the Jacamar configuration, for use outside of authorization.
}

// Config realizes the config_exec custom executor stage and is meant to be executed under the runner user.
// This means it will run without leveraing any authorized user or even a target executor specified in the
// configuration. Instead, details from the AbstractExecutor are leveraged to generated a valid JSON payload
// for the upstream runner to ingest. No local system changes should made as part of this stage. Any error
// produced by this function should be regarded as a system error.
func (a *AbstractExecutor) Config() error {
	js, err := a.configJSON()
	if err != nil {
		return fmt.Errorf("unable to construct job configuration payload: %w", err)
	}
	fmt.Println(js) // Print configuration to STDOUT
	return nil
}

// Prepare realizes generic aspects of the prepare_exec custom executor stage prior
// to calling the associated Executor interface.
func (a *AbstractExecutor) Prepare(e Executor) error {
	if err := usertools.CreateDirectories(a.Auth); err != nil {
		return err
	}
	return e.Prepare()
}

// Run realizes generic aspects of the run_exec custom executor stage prior to calling
// the associated Executor interface.
func (a *AbstractExecutor) Run(e Executor) error {
	defer os.Remove(a.ScriptPath) // Remove job script to avoid storing tokens locally.

	if a.Stage == "prepare_script" {
		// We use our own more detailed message, thus can ignore the GitLab generated one.
		msg := a.printPrepareMessage()
		fmt.Println(msg)
	}

	return e.Run()
}

// Cleanup realizes generic aspects of the cleanup_exec custom executor stage prior to
// calling the associated Executor interface.
func (a *AbstractExecutor) Cleanup(e Executor) error {
	defer a.cleanupScriptDir()

	return e.Cleanup()
}

func (a *AbstractExecutor) printPrepareMessage() string {
	var sb strings.Builder

	fmt.Fprintf(&sb, "Targeting %s execution\n", (a.Cfg.General()).Executor)
	fmt.Fprint(&sb, a.Auth.PrepareNotification())
	stamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Fprintf(&sb, "Local time: %v\n", stamp)

	return sb.String()
}

// cleanupScriptDir ensure post job logic for the scheduler created script direstory and all files
// found within are properly executed. User defined COPY_SCHEDULER_LOGS is used to determine a new
// target for the directory.
func (a *AbstractExecutor) cleanupScriptDir() {
	scriptDir := a.Auth.ScriptDir()
	if !a.Cfg.General().RetainLogs {
		defer os.RemoveAll(scriptDir)
	}

	// Copying the log file will be managed by the user's shell, all variables are realized.
	copyDest := os.Getenv(envparser.UserEnvPrefix + "COPY_SCHEDULER_LOGS")
	if copyDest != "" {
		if err := os.Chmod(scriptDir, usertools.FilePermissions); err != nil {
			a.Msg.Warn("unable to ensure permissionson script directory: %s", err.Error())
		}

		copyDest = filepath.Clean(strings.TrimSpace(copyDest))

		// We rely on executing the command via this method as it allows users
		// to embed environment variables which will then be properly resolved.
		out, err := a.Runner.ReturnOutput(fmt.Sprintf("mkdir -p %s && cp -aR %s %s/", copyDest, scriptDir, copyDest))
		if err != nil {
			a.Msg.Warn("error encountered while attempting to copy log directory: %s", out)
		}
	}
}
