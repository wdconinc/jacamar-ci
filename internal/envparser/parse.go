// Package envparser manages the analyzing and retrieving of the current application's environment
// in order to obtain context proved by the GitLab Runner's custom executor. The ideal scenario
// involves fetching the ExecutorEnv structure as early as possible during the job's preparation
// phase. Any missing required variables can lead to unexpected errors that should be avoided by
// strictly observing any error raised here.
package envparser

import (
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"os"
	"reflect"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/rules"
)

const (
	// UserEnvPrefix is the expected runner defined prefix for all environment variables
	// provided to the custom executor driver.
	UserEnvPrefix = "CUSTOM_ENV_"
	// StatefulEnvPrefix is the required application defined prefix for stateful (e.g. job)
	// environment variables.
	StatefulEnvPrefix = "JACAMAR_CI_"
	// UserVarTagName defines the structure tag used to identify the associated environment
	// variable set by the runner.
	UserVarTagName = "key"
	// RequiredKey defines the structure tag indicating if an environment variable is
	// required. This should be observed, jobs without required variables must be failed.
	RequiredKey = "required"
	// SysCodePrefix is the environment variable key for the preferred system failure exit status.
	SysCodePrefix = "SYSTEM_FAILURE_EXIT_CODE"
	// BuildCodePrefix is the environment variable key for the preferred build failure exit status.
	BuildCodePrefix = "BUILD_FAILURE_EXIT_CODE"
	// ScriptContentsPrefix is the prefix for all environment variables set with encoded contents.
	ScriptContentsPrefix = "JACAMAR_SCRIPT_CONTENTS_"
	// CustomBuildsDir expected environment variable key for a user defined custom directory.
	CustomBuildsDir = "CUSTOM_CI_BUILDS_DIR"
	jobResponseKey  = "JOB_RESPONSE_FILE"
)

var v *validator.Validate

// RequiredEnv identifies variables from the CustomEnv provided by the executor for easy retrieval.
// During configuration Jacamar-Auth take additional steps to validate all variables so they can
// be trusted during subsequent stages/processes.
type RequiredEnv struct {
	JobID        string `key:"CUSTOM_ENV_CI_JOB_ID"  validate:"number"`
	JobToken     string `key:"CUSTOM_ENV_CI_JOB_TOKEN"  validate:"authToken,max=64"`
	ConcurrentID string `key:"CUSTOM_ENV_CI_CONCURRENT_ID"  validate:"number,max=5"`
	RunnerShort  string `key:"CUSTOM_ENV_CI_RUNNER_SHORT_TOKEN"  validate:"authToken,len=8"`
	ServerURL    string `key:"CUSTOM_ENV_CI_SERVER_URL" validate:"url"`
	CIJobJWT     string // Identified and validated separately.
}

// StatefulEnv maintains variables provided back to the runner during the configuration
// that are then made available to subsequent stages. Some values are not required and may
// only be present depending on your configuration.
type StatefulEnv struct {
	// BaseDir UserContext.BaseDir - Required
	BaseDir string `key:"JACAMAR_CI_BASE_DIR" required:"true"`
	// BuildsDir UserContext.BuildsDir - Required
	BuildsDir string `key:"JACAMAR_CI_BUILDS_DIR" required:"true"`
	// CacheDir UserContext.CacheDir - Required
	CacheDir string `key:"JACAMAR_CI_CACHE_DIR" required:"true"`
	// ScriptDir UserContext.ScriptDir - Required
	ScriptDir string `key:"JACAMAR_CI_SCRIPT_DIR" required:"true"`
	// Username UserContext.UserName - Required
	Username string `key:"JACAMAR_CI_AUTH_USERNAME" required:"true"`
	// SharedGroup UserContext.SharedGroup - Optional
	SharedGroup string `key:"JACAMAR_CI_SHARED_GROUP" required:"false"`
	// ProjectPath JWT.project_path - Optional
	ProjectPath string `key:"JACAMAR_CI_PROJECT_PATH" required:"false"`
}

// ExecutorEnv maintains a view of all environment variables that are necessary for the completion
// of a CI job. Please note that all variables provided to the driver from the runner should
// remain available throughout the duration of the process.
type ExecutorEnv struct {
	RequiredEnv
	StatefulEnv
}

// ExitCodes returns both the SYSTEM_FAILURE_EXIT_CODE (default: 2) and BUILD_FAILURE_EXIT_CODE
// (default: 1 ) if defined by the custom executor. Uses default values if none found.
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

// SupportedPrefix ensures that the environment variable key provided has a supported prefix.
// This should be used to avoid sharing or closely analyzing environment variables not associated
// with the custom executor model. IMPORTANT: this does not guarantee security in cases where
// administratively defined variables match the prefix of runner defined ones.
func SupportedPrefix(s string) bool {
	if strings.HasPrefix(s, UserEnvPrefix) ||
		strings.HasPrefix(s, StatefulEnvPrefix) ||
		strings.HasPrefix(s, ScriptContentsPrefix) ||
		strings.HasPrefix(s, "TRUSTED_CI_") ||
		strings.HasPrefix(s, SysCodePrefix) ||
		strings.HasPrefix(s, BuildCodePrefix) {
		return true
	}

	return false
}

// EstablishScriptEnv splits the contents of a CI job script according to the maximum environment
// character length and set's every environment variable accordingly.
func EstablishScriptEnv(contents string, maxEnvChars int) []string {
	if contents == "" || maxEnvChars == 0 {
		return []string{}
	}

	encoded := base64.StdEncoding.EncodeToString([]byte(contents))
	l := len(encoded)
	n := 0

	env := make([]string, int(math.Ceil(float64(l)/float64(maxEnvChars))))

	for i := 0; i < l; i += maxEnvChars {
		if (l - i) <= maxEnvChars {
			env[n] = fmt.Sprintf(
				"%s%d=%s",
				ScriptContentsPrefix,
				n,
				encoded[i:],
			)
		} else {
			env[n] = fmt.Sprintf(
				"%s%d=%s",
				ScriptContentsPrefix,
				n,
				encoded[i:i+maxEnvChars],
			)
		}
		n++
	}

	return env
}

// RetrieveScriptEnv returns the full contents of a job script transferred via environment
// variables. An empty string will result in an error.
func RetrieveScriptEnv() (string, error) {
	var sb strings.Builder
	n := 0

	for {
		val, exists := os.LookupEnv(ScriptContentsPrefix + strconv.Itoa(n))
		if !exists {
			break
		}

		// Avoid passing large variables to new processes when not required.
		_ = os.Unsetenv(ScriptContentsPrefix + strconv.Itoa(n))

		sb.WriteString(val)
		n++
	}

	if sb.Len() == 0 {
		return "", errors.New("failed to retrieve script from environment")
	}

	decoded, err := base64.StdEncoding.DecodeString(sb.String())
	if err != nil {
		return "", fmt.Errorf("error decoding script contents, %w", err)
	}

	return string(decoded), nil
}

// Fetcher retrieves expected environment variables (required and stateful) and returns them via
// the ExecutorEnv struct. If any missing variables are detected (that are deemed required) an
// error message is returned.
func Fetcher(
	stateReq bool,
	c arguments.ConcreteArgs,
	opt configure.Options,
) (je ExecutorEnv, err error) {
	env := envMap()

	if err = (&je.RequiredEnv).keyVarMapping(env); err != nil {
		return
	}
	if err = (&je.RequiredEnv).override(opt); err != nil {
		return
	}
	if err = responseFlow(je.RequiredEnv, c, opt); err != nil {
		return
	}

	if stateReq {
		if err = (&je.StatefulEnv).keyVarMapping(env); err != nil {
			return
		}
	}

	return
}

// envMap returns current OS Environment as a map of [key] = value pairs
// that are identified as a supported prefix.
func envMap() map[string]string {
	env := os.Environ()
	m := make(map[string]string)

	for _, e := range env {
		if SupportedPrefix(e) {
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
		if tag == "" {
			continue
		} else if val == "" {
			return fmt.Errorf("missing required variable %s", tag)
		}
		r.setRequiredEnv(field.Name, val)
	}

	return v.Struct(r)
}

func (r *RequiredEnv) setRequiredEnv(field, value string) {
	val := reflect.ValueOf(r).Elem().FieldByName(field)
	if val.IsValid() {
		val.SetString(value)
	}
}

func (r *RequiredEnv) override(opt configure.Options) error {
	if opt.General.GitLabServer != "" {
		r.ServerURL = opt.General.GitLabServer
	}

	encoded, err := verifyJWTFormat()
	r.CIJobJWT = encoded

	return err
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
				return fmt.Errorf("missing stateful variable %s", tag)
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

// KeyVarMapping maps the expected key (struct tag UserVarTagName) to the
// established env map. Required values (struct tag RequiredKey) are observed.
// Only String types are supported in this workflow, any invalid field
// will result in an error message.
func KeyVarMapping(i interface{}, env map[string]string) error {
	if i == nil {
		return errors.New("invalid nil interface provided")
	}

	iType := reflect.TypeOf(i).Elem()
	for j := 0; j < iType.NumField(); j++ {
		id := j
		jField := iType.Field(id)
		jValue := reflect.ValueOf(i).Elem().Field(id)

		if jValue.Kind() != reflect.String {
			return fmt.Errorf("invalid field type (%v) encountered", jValue.Kind())
		}

		tag := jField.Tag.Get(UserVarTagName)
		req := jField.Tag.Get(RequiredKey)
		val := env[tag]

		if val == "" {
			if strings.ToLower(req) == "true" {
				return fmt.Errorf("missing expected environment variable %s", tag)
			}
			continue
		}

		jValue.SetString(val)
	}

	return nil
}

func init() {
	v = validator.New()
	_ = v.RegisterValidation("gitlabToken", rules.CheckGitLabToken)
	_ = v.RegisterValidation("authToken", rules.CheckAuthToken)
	_ = v.RegisterValidation("jwt", rules.CheckJWT)
}
