// Package logging maintins interface for two core supproted types of logging
// that occur within Jacamar. First is communication with the job log that is
// handled via a Messenger. Secondly is the optionally configured system
// logging that is provided via the Logger. Any system loggin is targed at
// a privileged user with Jacamar-Auth.
package logging

// Using the same codes as upstream GitLab.
const (
	ANSIBoldRed   = "\033[31;1m" // Error
	ANSIBoldGreen = "\033[32;1m" // Notify
	ANSIYellow    = "\033[0;33m" // Warning
	ANSIReset     = "\033[0;m"
	ANSIClear     = "\033[0K"
)

// Messenger is the interface to conveying key user information to the
// current CI job log via stdout/stderr to the GitLab runner. Messages
// of sufficient lever can be wrapped in appropriate ANSI characters to
// increase visibility to the user.
type Messenger interface {
	Stdout(string, ...interface{})
	Stderr(string, ...interface{})
	Warn(string, ...interface{})
	Notify(string, ...interface{})
	Error(string, ...interface{})
}

// Logger is the interface for interacting the with the configured system logger.
// Any message conveyed to the interface will be provided sufficient context prior
// to logging.
type Logger interface {
	Debug(string)
	Error(string)
	Info(string)
	Warning(string)
}
