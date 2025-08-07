// Package rules maintains established validation for shared aspects relating
// to either Jacamar specifically or the ECP CI effort as a whole. All checks
// that have been defined realize the validator.Func interface for the
// github.com/go-playground/validator/v10 and are meant to be a component in
// any validation strategy.
package rules

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

const (
	// Observe 8KB size maximum fallback for any check. Most can enforce
	// lower values if identified (nginx.org/en/docs/http/ngx_http_core_module.html).
	maxHeaderKB = 8192
)

var (
	authTokenRegexp     = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9-_.~]*$`) // #nosec G101
	directoryRegexp     = regexp.MustCompile(`^(/[\w\-.]+)+/?$`)
	jwtRegexp           = regexp.MustCompile(`^[A-Za-z0-9-_]+\.[A-Za-z0-9-_]+\.[A-Za-z0-9-_]+$`)
	projPathRegexp      = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9-_./]+$`)
	customUserKeyRegexp = regexp.MustCompile(`^([a-zA-Z0-9-_]{4,64})$`)
	unexpandedDirRegexp = regexp.MustCompile(`^(/?[\w\-.^${}]+)+/?$`)
	usernameRegexp      = regexp.MustCompile(`^([a-zA-Z0-9][a-zA-Z0-9._-]{0,254})$`)
	runnerShortRegexp   = regexp.MustCompile(`^[a-zA-Z0-9-_.~]{4,32}$`)
)

// NewValidator generates a new validator with the following custom rules registered:
//   - authToken (string): optionally ensures a valid generic authorization token has been
//     supplied that contains no potentially malicious characters and generic maximum length.
//   - directory (string): verifies the validity of an expected Unix path without checking for
//     its existence on the system. Non-absolute paths are allowed.
//   - gitlabToken (string): optionally ensures a potential GitLab job/personal/deploy token is present
//     and potentially invalid web characters are not included.
//   - jwt (string): provide basic check of characters found in a valid JSON Web Token.
//   - projectPath (string): ensures the values adheres to expectations of group/project.
//   - customUserKey (string): alphanumeric, underscore, and hyphen characters only, requires length between
//     4 and 64. Intended for cases where a user define key/id/name is required.
//   - qualifiedDir (string): verifies the validity of an expected Unix path without checking
//     for its existence on the system. Absolute and fully qualified (filepath.Clean should not
//     be required by provided value) is required.
//   - unexpandedDirectory (string): identify if a valid directory is found with potentially
//     un-expanded keys allowed, without checking for its existence on the system or required
//     it be fully qualified.
//   - username (string): optionally examines the provided username for validity based upon
//     the GitLab server requirements while observing potentially egregious unix characters.
//   - runnerShort (string): the GitLab provided CI_RUNNER_SHORT_TOKEN.
func NewValidator() *validator.Validate {
	v := validator.New()

	_ = v.RegisterValidation("authToken", checkAuthToken)
	_ = v.RegisterValidation("directory", checkDirectory)
	_ = v.RegisterValidation("gitlabToken", checkGitLabToken)
	_ = v.RegisterValidation("jwt", checkJWT)
	_ = v.RegisterValidation("projectPath", checkProjectPath)
	_ = v.RegisterValidation("customUserKey", checkCustomUserKey)
	_ = v.RegisterValidation("qualifiedDir", checkQualifiedDirectory)
	_ = v.RegisterValidation("unexpandedDirectory", checkUnexpandedDirectory)
	_ = v.RegisterValidation("username", checkUsername)
	_ = v.RegisterValidation("runnerShort", checkRunnerShort)

	return v
}

var checkAuthToken validator.Func = func(fl validator.FieldLevel) bool {
	return optionalStrField(fl, authTokenRegexp)
}

var checkDirectory validator.Func = func(fl validator.FieldLevel) bool {
	return requiredStrField(fl, directoryRegexp)
}

var checkGitLabToken validator.Func = func(fl validator.FieldLevel) bool {
	return checkAuthToken(fl)
}

var checkJWT validator.Func = func(fl validator.FieldLevel) bool {
	return requiredStrField(fl, jwtRegexp)
}

var checkProjectPath validator.Func = func(fl validator.FieldLevel) bool {
	return requiredStrField(fl, projPathRegexp)
}

var checkCustomUserKey validator.Func = func(fl validator.FieldLevel) bool {
	return requiredStrField(fl, customUserKeyRegexp)
}

var checkQualifiedDirectory validator.Func = func(fl validator.FieldLevel) bool {
	return checkDirectory(fl) && cleanPath(fl.Field().String())
}

var checkUnexpandedDirectory validator.Func = func(fl validator.FieldLevel) bool {
	return requiredStrField(fl, unexpandedDirRegexp)
}

var checkUsername validator.Func = func(fl validator.FieldLevel) bool {
	return optionalStrField(fl, usernameRegexp)
}

var checkRunnerShort validator.Func = func(fl validator.FieldLevel) bool {
	return requiredStrField(fl, runnerShortRegexp)
}

//

func cleanPath(path string) bool {
	// Legitimate cases where trailing "/" suffix is expected.
	str := strings.TrimSuffix(path, "/")

	if !filepath.IsAbs(str) || str != filepath.Clean(str) {
		return false
	}

	return true
}

func maximumHeader(s string) bool {
	// This is not strictly true for all potentially instance, but does at least set a
	// ceiling for otherwise uncapped values.
	return len(s) > maxHeaderKB
}

func optionalStrField(fl validator.FieldLevel, re *regexp.Regexp) bool {
	if s, ok := fl.Field().Interface().(string); ok {
		if maximumHeader(s) {
			return false
		} else if s == "" {
			return true
		}

		return re.MatchString(s)
	}

	return false
}

func requiredStrField(fl validator.FieldLevel, re *regexp.Regexp) bool {
	if s, ok := fl.Field().Interface().(string); ok {
		if s == "" || maximumHeader(s) {
			return false
		}

		return re.MatchString(s)
	}

	return false
}
