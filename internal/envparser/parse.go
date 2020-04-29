// Package envparser manages the analyzing and retrieving of the current
// application's environment in order to obtain context proved by the
// GitLab Runner's custom executor.
package envparser

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
)

const (
	UserEnvPrefix     = "CUSTOM_ENV_" // prefix for user influence environmental variables
	StatefulEnvPrefix = "HPC_EXECUTOR_"
	UserVarTagName    = "key"
	RequiredKey       = "required"
	SysCodePrefix     = "SYSTEM_FAILURE_EXIT_CODE"
	BuildCodePrefix   = "BUILD_FAILURE_EXIT_CODE"
)

// RequiredEnv identifies and separate required variables from the CustomEnv
// provided by the executor for easy retrival.
type RequiredEnv struct {
	ConcurrentID     string `key:"CUSTOM_ENV_CI_CONCURRENT_PROJECT_ID"`
	ProjectSlug      string `key:"CUSTOM_ENV_CI_PROJECT_PATH_SLUG"`
	RunnerShortToken string `key:"CUSTOM_ENV_CI_RUNNER_SHORT_TOKEN"`
	UserLogin        string `key:"CUSTOM_ENV_GITLAB_USER_LOGIN"`
	JobID            string `key:"CUSTOM_ENV_CI_JOB_ID"`
}

// StatefulEnv maintains variables provided back to the runner during the configuration
// that are then made available to subsequent stages.
type StatefulEnv struct {
	Username    string `key:"HPC_EXECUTOR_AUTH_USERNAME" required:"true"` // ValidUser.UserName
	RequestUser string `key:"HPC_EXECUTOR_REQUEST_USER" required:"false"` // ValidUser.RequestUser
	SharedGroup string `key:"HPC_EXECUTOR_SHARED_GROUP" required:"false"` // ValidUser.SharedGroup
	BaseDir     string `key:"HPC_EXECUTOR_BASE_DIR" required:"true"`      // ValidUser.BaseDir
	BuildsDir   string `key:"HPC_EXECUTOR_BUILDS_DIR" required:"true"`    // ValidUser.BuildsDir
	CacheDir    string `key:"HPC_EXECUTOR_CACHE_DIR" required:"true"`     // ValidUser.CacheDir
	ScriptDir   string `key:"HPC_EXECUTOR_SCRIPT_DIR" required:"true"`    // ValidUser.ScriptDir
}

type ExecutorEnv struct {
	SysExitCode   int // Signal system failure by exiting the process with the error code specified
	BuildExitCode int // Signal build failure by exiting the process with the error code specified
	RequiredEnv
	StatefulEnv
}

// Fetcher retrieves all appropriate environmental variables provided by the
// custom executor.
func Fetcher(stateReq bool) (ExecutorEnv, error) {
	je := ExecutorEnv{
		RequiredEnv: RequiredEnv{},
		StatefulEnv: StatefulEnv{},
	}

	cEnv := envByPrefix(UserEnvPrefix)
	if err := (&je.RequiredEnv).keyVarMapping(cEnv); err != nil {
		return je, err
	}

	if stateReq {
		sEnv := envByPrefix(StatefulEnvPrefix)
		if err := (&je.StatefulEnv).keyVarMapping(sEnv); err != nil {
			return je, err
		}
	}

	return je, nil
}

// ExitCodes returns both the SYSTEM_FAILURE_EXIT_CODE (default: 2) and
// BUILD_FAILURE_EXIT_CODE (default: 1 ) if defined by the custom
// executor. Uses default values if none found.
func ExitCodes() (sysExit, buildExit int) {
	var buildErr, sysErr error
	ce := os.Environ()
	for _, e := range ce {
		if strings.HasPrefix(e, SysCodePrefix) {
			se := strings.Join(strings.Split(e, "=")[1:], "=")
			sysExit, sysErr = strconv.Atoi(se)

		} else if strings.HasPrefix(e, BuildCodePrefix) {
			be := strings.Join(strings.Split(e, "=")[1:], "=")
			buildExit, buildErr = strconv.Atoi(be)
		}
	}

	if buildExit == 0 || buildErr != nil {
		buildExit = 1
	}
	if sysExit == 0 || sysErr != nil {
		sysExit = 2
	}

	return
}

// envByPrefix returns all environmental variables, removing the identifying prefix
func envByPrefix(prefix string) map[string]string {
	m := make(map[string]string)
	ce := os.Environ()

	for _, e := range ce {
		if strings.HasPrefix(e, prefix) {
			k := strings.Split(e, "=")[0]
			v := strings.Join(strings.Split(e, "=")[1:], "=")
			m[k] = v
		}
	}

	return m
}

func (r *RequiredEnv) keyVarMapping(env map[string]string) error {
	t := reflect.TypeOf(*r)
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		tag := field.Tag.Get(UserVarTagName)
		val := env[tag]
		if val == "" {
			return fmt.Errorf("missing required variable %s", tag)
		}
		r.setRequiredEnv(field.Name, val)
	}

	return nil
}

func (r *RequiredEnv) setRequiredEnv(field, value string) {
	v := reflect.ValueOf(r).Elem().FieldByName(field)
	if v.IsValid() {
		v.SetString(value)
	}
}

func (s *StatefulEnv) keyVarMapping(env map[string]string) error {
	t := reflect.TypeOf(*s)
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		tag := field.Tag.Get(UserVarTagName)
		req := field.Tag.Get(RequiredKey)
		val := env[tag]
		if val == "" {
			if req == "true" {
				return fmt.Errorf("missing required stateful variable %s", tag)
			}
			continue
		}
		s.setRequiredEnv(field.Name, val)
	}

	return nil
}

func (s *StatefulEnv) setRequiredEnv(field, value string) {
	v := reflect.ValueOf(s).Elem().FieldByName(field)
	if v.IsValid() {
		v.SetString(value)
	}
}
