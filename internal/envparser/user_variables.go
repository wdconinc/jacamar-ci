package envparser

import (
	"errors"
	"os"
	"regexp"
)

// TrustJobToken returns the CI Job Token as provided by the runner.
func TrustJobToken() string {
	return os.Getenv("TRUSTED_CI_JOB_TOKEN")
}

// verifyJWTFromat checks the encoded JWT against regular expression and
// returns if conditions meet.
func verifyJWTFromat() (string, error) {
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
