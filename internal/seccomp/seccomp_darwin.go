// +build darwin

// Package seccomp for managing Jacamar's bindings for libseccomp, raises error on Darwin.
// This is to help avoid errors while developing on a Mac.
package seccomp

import (
	"errors"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
)

// Establish will fail on Darwin.
func Establish(opt configure.Options) error {
	return errors.New("seccomp not supported on MacOS")
}
