// Package utils is only for supporting the jacamar-utils application. This seeks to support
// a most friendly, command line driven set of interactions for both administrator as well
// as users with the sometimes complicated requirements that come with registration,
// configuring, and maintaining Jacamar CI.
package utils

import (
	"os"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
)

var (
	msg                  logging.Messenger
	errExit, successExit func()
)

// Run manages the complete workflow for any subcommand relating to admin/user utilities not
// part of the traditional custom executor workflow.
func Run(c arguments.ConcreteArgs) {
	switch {
	case c.EnvCmd != nil:
		if err := envIdentifications(*c.EnvCmd, msg); err != nil {
			failure(err.Error())
		}
	default:
		failure("unsupported subcommand detected")
	}

	// successfully close application
	successExit()
}

func failure(s string) {
	msg.Error(s)
	errExit()
}

func init() {
	msg = logging.NewMessenger()
	errExit = func() { os.Exit(1) }
	successExit = func() { os.Exit(0) }
}
