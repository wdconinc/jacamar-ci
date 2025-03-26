// SPDX-License-Identifier: (Apache-2.0 OR MIT)

// Package rules maintains established validation for shared aspects relating
// to either Jacamar specifically or general id token interactions. All checks
// that have been defined realize the validator.Func interface for the
// github.com/go-playground/validator/v10 and are meant to be a component in
// any validation strategy.
//
// Example code:
//
//	 type Header struct {
//	     Alg string `json:"alg" validate:"len=5,alphanum"`
//	     Kid string `json:"kid" validate:"kid"`
//	     Typ string `json:"typ" validate:"eq=JWT"`
//	 }
//
//	 func Assert(h Header) error {
//		    v := validator.New()
//			_ = v.RegisterValidation("kid", checkKID)
//		    return v.Struct(h)
//	 }
//
// When using any rules within this package ensure that the desired value is
// optional or required. Many rules established are labeled as optional, meaning
// the lack of an expected value is acceptable and the maximum length should always
// be enforced via the go-playground/validator maximum structure flag. In these cases
// combining rules others found in validator package may be required. Additionally,
// always check the expected value type outlined in the function documentation. Type
// conversations are not handled and strict expectation are required to avoid failures.
package rules

import (
	"regexp"

	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
)

const (
	kidRegexp            = `^[a-zA-Z0-9\-_\.]{1,128}$`
	pipelineSourceRegexp = `^[a-zA-Z_\-]{0,100}$`
	projectPathRegexp    = `^[a-zA-Z0-9][a-zA-Z0-9-_./+]{1,500}$`
	urlRegexp            = `^[a-zA-Z0-9.\-+_:/@]*$`
	usernameRegexp       = `^([a-zA-Z0-9][a-zA-Z0-9._-]{0,254})$`
)

// NewValidator generates a new validator with the following custom rules registered:
//   - kid (string): key ID found in JWT header.
//   - projectPathRegexp (string): ensures the values adheres to basic expectations of a GitLab
//     group/project.
//   - pipelineSource (string): structure of a CI_PIPELINE_SOURCE
//   - potentialURL (string, []string): potential URL found in JWT fields such as iss/aud.
//   - ref (string): limited checks regarding an incoming ref/type/environment for Git commit.
//   - username (string): validate provided username based upon GitLab server requirements
//     while observing potentially egregious unix characters.
func NewValidator() *validator.Validate {
	v := validator.New()

	_ = v.RegisterValidation("kid", checkKID)
	_ = v.RegisterValidation("potentialURL", checkURL)
	_ = v.RegisterValidation("pipelineSource", checkPipelineSource)
	_ = v.RegisterValidation("projectPath", checkProjectPath)
	_ = v.RegisterValidation("username", checkUsername)

	return v
}

var checkKID validator.Func = func(v validator.FieldLevel) bool {
	if s, ok := v.Field().Interface().(string); ok {
		return regexp.MustCompile(kidRegexp).MatchString(s)
	}

	return false
}

var checkPipelineSource validator.Func = func(v validator.FieldLevel) bool {
	if s, ok := v.Field().Interface().(string); ok {
		return regexp.MustCompile(pipelineSourceRegexp).MatchString(s)
	}

	return false
}

var checkProjectPath validator.Func = func(v validator.FieldLevel) bool {
	if s, ok := v.Field().Interface().(string); ok {
		return regexp.MustCompile(projectPathRegexp).MatchString(s)
	}

	return false
}

var checkURL validator.Func = func(v validator.FieldLevel) bool {
	var urls []string
	if s, ok := v.Field().Interface().(string); ok {
		urls = []string{s}
	} else if cs, ok := v.Field().Interface().(jwt.ClaimStrings); ok {
		urls = cs
	} else {
		return false
	}

	r := regexp.MustCompile(urlRegexp)
	for _, val := range urls {
		// https://www.ietf.org/rfc/rfc3986.txt
		// We should not accept any delimiting characters that may be used
		// outside the host or immediate path of a valid URL. In some older
		// cases a http prefix might not be included.
		if !r.MatchString(val) {
			return false
		}
	}

	return true
}

var checkUsername validator.Func = func(v validator.FieldLevel) bool {
	if s, ok := v.Field().Interface().(string); ok {
		return regexp.MustCompile(usernameRegexp).MatchString(s)
	}

	return false
}
