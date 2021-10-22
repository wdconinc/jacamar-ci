// Package rules maintains established validation for shared aspects relating
// to either Jacamar specifically or the ECP CI effort as a whole. All checks
// that have been defined realize the validator.Func interface for the
// github.com/go-playground/validator/v10 and are meant to be a component in
// any validation strategy.
//
// Example code:
//
//      type Header struct {
//      	Alg string `json:"alg" validate:"len=5,alphanum"`
//	        Kid string `json:"kid" validate:"kid"`
//	        Typ string `json:"typ" validate:"eq=JWT"`
//      }
//
//      func Assert(h Header) error {
//          v := validator.New()
//	        _ = v.RegisterValidation("kid", rules.CheckKID)
//          return v.Struct(h)
//      }
//
// When using any rules within this package ensure that the desired value is
// optional or required. Many rules established are labeled as optional, meaning
// the lack of an expected value is acceptable. In these cases combining rules
// others found in validator package may be required. Additionally, always check
// the expected value type outlined in the function documentation. Type
// conversations are not handled and strict expectation are required to avoid failures.
//
package rules

import (
	"fmt"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

const (
	// Observe 8k fond in Nginx to set a potential maximum
	// (nginx.org/en/docs/http/ngx_http_core_module.html).
	maxHeaderKB = 8192
)

// CheckUsername optionally examines the provided username for validity based upon
// the GitLab server requirements while observing potentially egregious unix
// characters. Implements validator.Func for String types only.
func CheckUsername(v validator.FieldLevel) bool {
	if v.Field().Kind() != reflect.String {
		return false
	} else if v.Field().String() == "" {
		return true
	}

	matched, _ := regexp.MatchString(
		`^([a-zA-Z0-9][a-zA-Z0-9._-]{0,254})$`,
		v.Field().String(),
	)
	return matched
}

// CheckSHA256 ensures the string matches the structure of a SHA256 checksum,
// implements validator.Func for string type.
func CheckSHA256(v validator.FieldLevel) bool {
	if v.Field().Kind() != reflect.String {
		return false
	}

	matched, _ := regexp.MatchString(`^[A-Fa-f0-9]{64}$`, v.Field().String())

	return matched
}

// CheckProjectPath ensures the values adheres to expectations of a GitLab group/project.,
// implements validator.Func. Path can contain only letters, digits, '_', '-' and '.'.
// Cannot start with '-', end in '.git' or end in '.atom'.
func CheckProjectPath(v validator.FieldLevel) bool {
	if v.Field().Kind() != reflect.String {
		return false
	}

	str := v.Field().String()
	if strings.HasPrefix(str, "-") ||
		strings.HasSuffix(str, ".git") ||
		strings.HasSuffix(str, ".atom") {
		return false
	} else if maximumHeader([]byte(str)) {
		return false
	}

	matched, _ := regexp.MatchString(`^[a-zA-Z0-9][a-zA-Z0-9-_./]+$`, str)

	return matched
}

// CheckKID ensures a valid Key ID in a JWT header, implement validator.Func for string type.
func CheckKID(v validator.FieldLevel) bool {
	if v.Field().Kind() != reflect.String {
		return false
	}

	if maximumHeader([]byte(v.Field().String())) {
		return false
	}

	matched, _ := regexp.MatchString(`^[a-zA-Z0-9-_]+$`, v.Field().String())

	return matched
}

// CheckSubject ensures the subject (sub) of a GitLab job jwt is valid,
// implements validator.Func for gitlabjwt.Claims.Sub structure.
func CheckSubject(v validator.FieldLevel) (result bool) {
	if v.Parent().Kind() == reflect.Struct {
		id := v.Parent().FieldByName("JobID").String()
		if id == "" {
			return false
		}
		result = v.Field().String() == fmt.Sprintf("job_%s", id)
	}
	return
}

// CheckGitLabToken optionally ensures a potential GitLab job/personal/deploy token is present
// and potentially invalid web characters are not included. The length of the token is not
// guaranteed to correctly match all potentially token types.
// Implements validator.Func for String types only.
func CheckGitLabToken(v validator.FieldLevel) bool {
	// Pass validation to generic auth token to avoid expectant modifications
	// to a GitLab generated token for the time being.
	return CheckAuthToken(v)
}

// CheckAuthToken optionally ensures a valid generic authorization token has been
// supplied that contains no potentially malicious characters and generic maximum
// header length. Implements validator.Func for String types only.
func CheckAuthToken(v validator.FieldLevel) bool {
	if v.Field().Kind() != reflect.String {
		return false
	}

	if maximumHeader([]byte(v.Field().String())) {
		return false
	} else if v.Field().String() == "" {
		return true
	}

	matched, _ := regexp.MatchString(
		`^[a-zA-Z0-9-_][a-zA-Z0-9-_.~]*$`,
		v.Field().String(),
	)

	return matched
}

// CheckJWT provide basic check of characters found in a valid JSON Web Token,
// implements validator.Func.
func CheckJWT(v validator.FieldLevel) bool {
	if v.Field().Kind() != reflect.String {
		return false
	}

	if maximumHeader([]byte(v.Field().String())) {
		return false
	}

	matched, _ := regexp.MatchString(
		`^[A-Za-z0-9-_]+\.[A-Za-z0-9-_]+\.[A-Za-z0-9-_]+$`,
		v.Field().String(),
	)

	return matched
}

// CheckDirectory verifies the validity of an expected Unix path without checking for
// its existence on the system. Non-absolute paths are allowed.
// Implements validator.Func for String types only.
func CheckDirectory(v validator.FieldLevel) bool {
	if v.Field().Kind() != reflect.String {
		return false
	}

	str := v.Field().String()
	if len(str) == 0 || len([]byte(str)) > 4096 {
		return false
	}
	matched, _ := regexp.MatchString(`^(/[\w\-.^ ]+)+/?$`, str)

	return matched
}

// CheckQualifiedDirectory verifies the validity of an expected Unix path without checking
// for  its existence on the system. Absolute and fully qualified (filepath.Clean should not
// be required by provided value) is required. Implements validator.Func for String types only.
func CheckQualifiedDirectory(v validator.FieldLevel) bool {
	matched := CheckDirectory(v)

	return matched && cleanPath(v.Field().String())
}

// CheckUnexpandedDirectory identify if a valid directory is found with potentially
// un-expanded keys allowed, without checking for its existence on the system or required
// it be fully qualified. Implements validator.Func for String types only.
func CheckUnexpandedDirectory(v validator.FieldLevel) bool {
	if v.Field().Kind() != reflect.String {
		return false
	}

	str := v.Field().String()
	if len(str) == 0 || len([]byte(str)) > 4096 {
		return false
	}
	matched, _ := regexp.MatchString(`^(/?[\w\-.^${}]+)+/?$`, str)

	return matched
}

func cleanPath(path string) bool {
	// Legitimate cases where trailing "/" suffix is expected.
	str := strings.TrimSuffix(path, "/")

	if !filepath.IsAbs(str) || str != filepath.Clean(str) {
		return false
	}

	return true
}

// CheckPipelineSource verifies the structure of a CI_PIPELINE_SOURCE string and no potentially
// illegal characters. The string itself is not checked ot ensure it is recognized as a source.
// Implements validator.Func for String types only.
func CheckPipelineSource(v validator.FieldLevel) bool {
	if v.Field().Kind() != reflect.String {
		return false
	}

	matched, _ := regexp.MatchString(
		`^[a-z_]*$`,
		v.Field().String(),
	)

	return matched
}

func maximumHeader(b []byte) bool {
	// This is not strictly true for all potentially instance, but does at least set a
	// ceiling for otherwise uncapped values.
	return len(b) > maxHeaderKB
}
