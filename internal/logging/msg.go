package logging

import (
	"fmt"
	"os"
)

// Using the same codes as upstream GitLab.
const (
	ANSIBoldRed    = "\033[31;1m" // Error
	ANSIBoldGreen  = "\033[32;1m" // Notify
	ANSIYellow     = "\033[0;33m" // Warning
	ANSIReset      = "\033[0;m"
	logPermissions = 0600
)

// Messenger is the interface to conveying key user information to the
// current CI job log via stdout/stderr to the GitLab runner. Messages
// of sufficient lever can be wrapped in appropriate ANSI characters to
// increase visibility to the user.
type Messenger interface {
	// Stdout prints a formatted message (no color) to stdout.
	Stdout(msg string, a ...interface{})
	// Stderr prints a formatted message (no color) to stderr.
	Stderr(msg string, a ...interface{})
	// Warn prints a formatted message (yellow text) to stdout.
	Warn(msg string, a ...interface{})
	// Notify prints a formatted message (bold green text) to stdout.
	Notify(msg string, a ...interface{})
	// Error prints a formatted message (bold red text) to stderr.
	Error(msg string, a ...interface{})
}

type jobLog struct{}

// NewMessenger generates a functional Messenger interface that should be used
// to convey details/messages to the job log.
func NewMessenger() Messenger {
	return jobLog{}
}

//

// Stdout prints a formatted message (no color) to stdout.
func (j jobLog) Stdout(msg string, a ...interface{}) {
	msg = format(msg, a...)
	printStdout(msg)
}

// Stderr prints a formatted message (no color) to stderr.
func (j jobLog) Stderr(msg string, a ...interface{}) {
	msg = format(msg, a...)
	printStderr(msg)
}

// Warn prints a formatted message (yellow text) to stdout.
func (j jobLog) Warn(msg string, a ...interface{}) {
	msg = ANSIYellow + format(msg, a...) + ANSIReset
	printStdout(msg)
}

// Notify prints a formatted message (bold green text) to stdout.
func (j jobLog) Notify(msg string, a ...interface{}) {
	msg = ANSIBoldGreen + format(msg, a...) + ANSIReset
	printStdout(msg)
}

// Error prints a formatted message (bold red text) to stderr.
func (j jobLog) Error(msg string, a ...interface{}) {
	msg = ANSIBoldRed + format(msg, a...) + ANSIReset
	printStderr(msg)
}

//

func format(msg string, a ...interface{}) string {
	if a == nil {
		return msg
	}

	return fmt.Sprintf(msg, a...)
}

func printStdout(msg ...interface{}) {
	_, _ = fmt.Fprintln(os.Stdout, msg...)
}

func printStderr(msg ...interface{}) {
	_, _ = fmt.Fprintln(os.Stderr, msg...)
}
