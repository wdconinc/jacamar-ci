// Package executors manages global aspects of the CI job before final responsibility
// for execution is handed over to the specified interface.
package executors

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logger"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
	"gitlab.com/ecp-ci/jacamar-ci/internal/usertools"
)

// Executor is the interface that manages the runnable operations associated with the GitLab Runner's
// custom-executor. Realization of this interfaces requires execution of the implemented stages, further
// documented online (https://docs.gitlab.com/runner/executors/custom.html). Each stage will be called
// at least once, with the Run occuring multiple time for each generates script.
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

// AbstractExecutor organizes all aspects of a job execution regardless of the target executor interface that
// may ultimately be used and dependent on the configuration a runner admin has specified. The assignments to
// somethese variables is directly related to the stage the executor is launched.
type AbstractExecutor struct {
	Auth        authuser.Authorized
	Cfg         configure.Configurer
	Env         envparser.ExecutorEnv
	Runner      runmechanisms.Runner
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

// configJson encodes the included proj struct as json and returns it as a string for stdout.
// The format matches the target STDOUT outlined in the gitlab custom executor.
func (a *AbstractExecutor) configJSON() (string, error) {
	host, err := os.Hostname()
	if err != nil {
		return "", err
	}

	state, err := buildState(a.Auth)
	if err != nil {
		return "", err
	}

	// Configuration (managed outside of StatefulEnv structure)
	state[configure.EnvVariable] = a.ExecOptions

	// proj is the struct for excepted json STDOUT in config_exec
	type proj struct {
		Builds   string            `json:"builds_dir"`           // The base directory where the working directory of the job will be created.
		Cache    string            `json:"cache_dir"`            // The base directory where local cache will be stored.
		Share    bool              `json:"builds_dir_is_shared"` // Defines whether the environment is shared between concurrent job or not.
		Hostname string            `json:"hostname"`             // The hostname to associate with job’s “metadata” stored by Runner. If undefined, the hostname is not set.
		State    map[string]string `json:"stateful_env"`         // Environmental variables (key/value pairs) to mantaine a custom state throughout the job.
	}

	p := &proj{
		Builds:   a.Auth.BuildsDir(),
		Cache:    a.Auth.CacheDir(),
		Share:    true,
		Hostname: host,
		State:    state,
	}

	data, err := json.Marshal(p)
	if err != nil {
		return "", err
	}

	return string(data), nil
}

// buildState leverages the ValidUser structure to generates a mapping of values to
// StatefulEnv keys that will be registered as part of the custom executors stateful
// variable management.
func buildState(au authuser.Authorized) (map[string]string, error) {
	state := au.BuildState()

	env := make(map[string]string)

	t := reflect.TypeOf(&state).Elem()
	v := reflect.ValueOf(&state).Elem()
	for i := 0; i < t.NumField(); i++ {
		fieldT := t.Field(i)
		fieldV := v.Field(i)

		tag := fieldT.Tag.Get(envparser.UserVarTagName)
		req := fieldT.Tag.Get(envparser.RequiredKey)

		if req == "true" && fieldV.String() == "" {
			return env, fmt.Errorf("unable to identify required stateful variable %s", tag)
		} else if req == "false" {
			continue
		}
		env[tag] = fieldV.String()
	}

	return env, nil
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
// TODO (paulbry) refactor since Jacamar is in userspace.
func (a *AbstractExecutor) cleanupScriptDir() {
	scriptDir := a.Auth.ScriptDir()
	if !(a.Cfg.Options()).General.RetainLogs {
		defer os.RemoveAll(scriptDir)
	}

	// Copying the log file will be managed by the user's shell, all variables are realized.
	copyDest := os.Getenv(envparser.UserEnvPrefix + "COPY_SCHEDULER_LOGS")
	if copyDest != "" {
		if !strings.HasSuffix(copyDest, "/") {
			copyDest = copyDest + "/"
		}
		out, err := a.Runner.ReturnOutput(fmt.Sprintf("mkdir -p %s && cp -R %s %s", copyDest, scriptDir, copyDest))
		if err != nil {
			logger.Warn("Error encountered while attempting to copy log directory: %s", out)
		}
	}
}

// ReadJobScript returns the string contents of the target file.
// TODO (paulbry) Move functionality to the transferFile run mechanism.
func ReadJobScript(file string) (string, error) {
	content, err := ioutil.ReadFile(filepath.Clean(file))
	if err != nil {
		return "", err
	}
	return string(content), nil
}
