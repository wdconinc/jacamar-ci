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

// Run manages operations for any subcommand relating to admin/user utilities not part of the
// traditional custom executor workflow. If a supported utility is identified the appropriation
// actions will be taken, including exiting the application if required. In cases where no
// supported subcommand is provided, Run will return to allow Jacamar to continue operations
// uninterrupted.
func Run(c arguments.ConcreteArgs) {
	var err error

	switch {
	case c.EnvCmd != nil:
		err = envIdentifications(*c.EnvCmd, msg)
	case c.ReportGitLabCmd != nil:
		err = reportGitLabStatus(*c.ReportGitLabCmd, msg)
	default:
		return
	}

	if err != nil {
		failure(err.Error())
	} else {
		// successfully close application
		successExit()
	}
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
