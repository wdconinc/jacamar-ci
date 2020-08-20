package envparser

import (
	"errors"
	"os"
	"regexp"
	"strings"
)

// NoBashProfile returns a boolean if the CI user has specified they are
// expecting a baseline bash environment created with the '--noprofile'
// argument.
func NoBashProfile() bool {
	return trueEnvVar(UserEnvPrefix + "JACAMAR_NO_BASH_PROFILE")
}

// EtcProfileOnly returns a boolean if the CI user has specified they are
// expecting a baseline bash environment created with the
// '--noprofile' argument and further ensuring /etc/profile is sourced
// prior to script execution.
func EtcProfileOnly() bool {
	return trueEnvVar(UserEnvPrefix + "JACAMAR_ETC_PROFILE_ONLY")
}

// CIJobJWT returns the JWT whose format has been verified but the
// signature/contents have not been.
func CIJobJWT() (string, error) {
	encoded := os.Getenv(UserEnvPrefix + "CI_JOB_JWT")
	re := regexp.MustCompile(`^[A-Za-z0-9-_=]+\.[A-Za-z0-9-_=]+\.[A-Za-z0-9-_=]*$`)
	if re.MatchString(encoded) {
		return encoded, nil
	}
	return "", errors.New("non-standard CI_JOB_JWT detected in environment, do not attempt to influence this variable")
}

// check if variable 'true' or '1'.
func trueEnvVar(key string) bool {
	v := os.Getenv(key)
	v = strings.ToLower(strings.TrimSpace(v))
	if v == "true" || v == "1" {
		return true
	}
	return false
}
