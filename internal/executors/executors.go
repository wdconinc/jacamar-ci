/*
	Add LICENSE details

	Package executors manages global aspects of the CI job before final responsibility
	for execution is handed over to the specified interface.
*/

package executors

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"reflect"
	"strings"
	"time"

	"gitlab.com/ecp-ci/hpc-executor/internal/authuser"
	"gitlab.com/ecp-ci/hpc-executor/internal/envparser"
	"gitlab.com/ecp-ci/hpc-executor/internal/execconfig"
	"gitlab.com/ecp-ci/hpc-executor/internal/helpers/usertools"
	"gitlab.com/ecp-ci/hpc-executor/internal/logger"
	"gitlab.com/ecp-ci/hpc-executor/internal/runmechanisms"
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

// JobConfig represents top level job details that can be leveraged at different stages, depending on
// requirements. The status of these variables is directly related to the stage the executor is launched.
type JobConfig struct {
	Stage       string // Name of the (sub)stage during run_exec currently being run.
	ScriptPath  string // Path to the generated script during run_exec.
	ExecOptions string // Contents of the HPC executor configuration, for use outside of authorization.
}

type AbstractExecutor struct {
	Env     envparser.ExecutorEnv
	Job     JobConfig
	Options execconfig.Options
	RunMech runmechanisms.RunMechanism
	Valid   authuser.ValidUser
}

const (
	HelperTools = "hpc-executor-tools"
)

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

func (a *AbstractExecutor) Prepare(exec Executor) error {
	if err := usertools.CreateDirectories(a.Valid); err != nil {
		return err
	}
	return exec.Prepare()
}

func (a *AbstractExecutor) Run(exec Executor) error {
	defer os.Remove(a.Job.ScriptPath) // Remove job script to avoid storing tokens locally.

	if a.Job.Stage == "prepare_script" {
		a.printPrepareMessage()
	}

	return exec.Run()
}

func (a *AbstractExecutor) Cleanup(exec Executor) error {
	defer a.cleanupScriptDir()

	return exec.Cleanup()
}

// configJson encodes the included proj struct as json and returns it as a string for stdout.
// The format matches the target STDOUT outlined in the gitlab custom executor.
func (a *AbstractExecutor) configJSON() (string, error) {
	host, err := os.Hostname()
	if err != nil {
		return "", err
	}

	state, err := buildState(a.Valid)
	if err != nil {
		return "", err
	}

	// Configuration (managed outside of StatefulEnv structure)
	state[execconfig.EnvVariable] = a.Job.ExecOptions

	// proj is the struct for excepted json STDOUT in config_exec
	type proj struct {
		Builds   string            `json:"builds_dir"`           // The base directory where the working directory of the job will be created.
		Cache    string            `json:"cache_dir"`            // The base directory where local cache will be stored.
		Share    bool              `json:"builds_dir_is_shared"` // Defines whether the environment is shared between concurrent job or not.
		Hostname string            `json:"hostname"`             // The hostname to associate with job’s “metadata” stored by Runner. If undefined, the hostname is not set.
		State    map[string]string `json:"stateful_env"`         // Environmental variables (key/value pairs) to mantaine a custom state throughout the job.
	}

	p := &proj{
		Builds:   a.Valid.BuildsDir,
		Cache:    a.Valid.CacheDir,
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
func buildState(vu authuser.ValidUser) (map[string]string, error) {
	state := envparser.StatefulEnv{
		Username:    vu.Username,
		RequestUser: vu.RequestUser,
		SharedGroup: vu.SharedGroup,
		BaseDir:     vu.BaseDir,
		BuildsDir:   vu.BuildsDir,
		CacheDir:    vu.CacheDir,
		ScriptDir:   vu.ScriptDir,
	}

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

func (a *AbstractExecutor) printPrepareMessage() {
	var sb strings.Builder

	fmt.Fprintf(&sb, "Targeting %s execution\n", a.Options.General.Executor)
	fmt.Fprintf(&sb, "Running as %s UID: %s GID: %s\n", a.Valid.Username,
		a.Valid.UID, a.Valid.GID)
	stamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Fprintf(&sb, "Local time: %v\n", stamp)

	fmt.Println(sb.String())
}

// cleanupScriptDir ensure post job logic for the scheduler created script direstory and all files
// found within are properly executed. User defined COPY_SCHEDULER_LOGS is used to determine a new
// target for the directory.
func (a *AbstractExecutor) cleanupScriptDir() {
	if !a.Options.General.RetainLogs {
		defer os.RemoveAll(a.Valid.ScriptDir)
	}

	// Copying the log file will be managed by the user's shell, all variables are realized.
	copyDest := os.Getenv(envparser.UserEnvPrefix + "COPY_SCHEDULER_LOGS")
	if copyDest != "" {
		if !strings.HasSuffix(copyDest, "/") {
			copyDest = copyDest + "/"
		}
		out, err := a.RunMech.RunReturnOutput(fmt.Sprintf("mkdir -p %s && cp -R %s %s", copyDest, a.Valid.ScriptDir, copyDest))
		if err != nil {
			logger.Warn("Error encountered while attempting to copy log directory: %s", out)
		}
	}
}

func (j JobConfig) ReadJobScript() (string, error) {
	content, err := ioutil.ReadFile(j.ScriptPath)
	if err != nil {
		return "", err
	}
	return string(content), nil
}
