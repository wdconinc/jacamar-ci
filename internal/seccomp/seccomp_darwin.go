// Package seccomp for managing Jacamar's bindings for libseccomp, raises error on Darwin.
// This is to help avoid errors while developing on a Mac.
package seccomp

import (
	"errors"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/configure"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/logging"
)

type Factory struct {
	Stage  string
	Opt    configure.Options
	Usr    authuser.UserContext
	SysLog logging.SysLog
}

// Establish will fail on Darwin.
func (f Factory) Establish() error {
	return errors.New("seccomp not supported on MacOS")
}

func SetNoNewPrivs() error {
	return nil
}
