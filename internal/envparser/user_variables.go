package envparser

import (
	"errors"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// GetEnvDefault attempts to obtain the value for a given key from the current
// OS environment, if not found the default value provided is instead used.
func GetEnvDefault(key, value string) string {
	tmpVal, found := os.LookupEnv(key)
	if found {
		return tmpVal
	}
	return value
}

// TrustJobToken returns the CI Job Token as provided by the runner.
func TrustJobToken() string {
	return os.Getenv("TRUSTED_CI_JOB_TOKEN")
}

// GitTrace if Git's tracing/debug is expected.
func GitTrace() bool {
	return TrueEnvVar(UserEnvPrefix + "GIT_TRACE")
}

// TrueEnvVar check if variable 'true' or '1'.
func TrueEnvVar(key string) bool {
	val, present := os.LookupEnv(key)
	if present {
		val = strings.ToLower(strings.TrimSpace(val))
		if val == "true" || val == "1" {
			return true
		}
	}

	return false
}

// ValidRunnerVersion identify if the runner version triggering the job is valid
// against the provided major.minor release version. Since we check against custom
// environmental variables this should only be used as a smoke test to avoid later
// difficult errors and not as a security requirement.
func ValidRunnerVersion(major, minor int) bool {
	val, found := os.LookupEnv(UserEnvPrefix + "CI_RUNNER_VERSION")
	if found {
		matched, _ := regexp.MatchString(`(\d+)\.(\d+)\.(\d+)[a-zA-Z0-9.\-\&_]{0,10}`, val)
		if matched {
			split := strings.Split(val, ".")
			majorInt, _ := strconv.Atoi(split[0])
			minorInt, _ := strconv.Atoi(split[1])

			if major == majorInt && minor <= minorInt {
				return true
			} else if major < majorInt {
				return true
			}
		}
	}

	return false
}

// verifyJWTFormat checks the encoded JWT against regular expression and
// returns if conditions meet.
func verifyJWTFormat() (string, error) {
	encoded, found := os.LookupEnv(UserEnvPrefix + "CI_JOB_JWT")
	// JWT is not required in all cases, when required and not present
	// it'll fail later with a more helpful error message.
	if found {
		re := regexp.MustCompile(`^[A-Za-z0-9-_=]+\.[A-Za-z0-9-_=]+\.[A-Za-z0-9-_=]*$`)
		if !re.MatchString(encoded) {
			return "", errors.New(
				"non-standard CI_JOB_JWT detected in environment, do not change this variable",
			)
		}
	}
	return encoded, nil
}
