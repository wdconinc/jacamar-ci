package executors

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/version"
)

// proj is the struct for excepted json STDOUT in config_exec
type proj struct {
	Builds   string            `json:"builds_dir"`           // The base directory where the working directory of the job will be created.
	Cache    string            `json:"cache_dir"`            // The base directory where local cache will be stored.
	Share    bool              `json:"builds_dir_is_shared"` // Defines whether the environment is shared between concurrent job or not.
	Hostname string            `json:"hostname"`             // The hostname to associate with job’s “metadata” stored by Runner. If undefined, the hostname is not set.
	State    map[string]string `json:"job_env"`              // Environmental variables (key/value pairs) to mantaine a custom state throughout the job.
	Driver   map[string]string `json:"driver"`               // Information relating to Jacamar (driver) and current version.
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

	p := &proj{
		Builds:   a.Runner.BuildsDir(),
		Cache:    a.Runner.CacheDir(),
		Share:    a.Auth.SharedBuildsDir(),
		Hostname: host,
		State:    state,
		Driver: map[string]string{
			"name":    "Jacamar CI",
			"version": version.Version(),
		},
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
		} else if req == "false" || !strings.HasPrefix(tag, envparser.StatefulEnvPrefix) {
			continue
		}
		env[tag] = fieldV.String()
	}

	return env, nil
}
