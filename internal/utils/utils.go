// Package utils supports focused, command line driven set of interactions for user
// scoped applications only.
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

// Run manages operations for any subcommand relating to utilities not part of the traditional
// custom executor workflow. If a supported utility is identified the appropriation actions
// will be taken, including exiting the application. In cases without a supported subcommand
// not action will be taken.
func Run(c arguments.ConcreteArgs) {
	var err error

	switch {
	case c.EnvCmd != nil:
		err = envIdentifications(*c.EnvCmd, msg)
	case c.ReportGitLabCmd != nil:
		err = reportGitLabStatus(*c.ReportGitLabCmd, msg)
	case c.ReportGitHubCmd != nil:
		err = reportGitHubStatus(*c.ReportGitHubCmd, msg)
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
