// Package seccomp for managing Jacamar's bindings for libseccomp, raises error on Darwin.
// This is to help avoid errors while developing on a Mac.
package seccomp

import (
	"errors"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
)

type Factory struct {
	Stage  glstages.Stage
	Opt    configure.Options
	Usr    authuser.UserContext
	SysLog logging.SysLog
}

// Establish will fail on Darwin.
func (Factory) Establish() error {
	return errors.New("seccomp not supported on MacOS")
}

func SetNoNewPrivs() error {
	return nil
}
