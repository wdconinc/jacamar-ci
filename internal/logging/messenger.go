package logging

import (
	"fmt"
	"os"
)

type jobLog struct{}

// NewMessenger generates a functional Messenger interface that should be used
// to convey details/messages to the job log.
func NewMessenger() Messenger {
	return jobLog{}
}

// Stdout prints a formatted message (no color) to stdout.
func (j jobLog) Stdout(msg string, a ...interface{}) {
	printStdout(fmt.Sprintf(msg, a...))
}

// Stderr prints a formatted message (no color) to stderr.
func (j jobLog) Stderr(msg string, a ...interface{}) {
	printStderr(fmt.Sprintf(msg, a...))
}

// Warn prints a formatted message (yellow text) to stdout.
func (j jobLog) Warn(msg string, a ...interface{}) {
	msg = ANSIYellow + fmt.Sprintf(msg, a...) + ANSIReset
	printStdout(msg)
}

// Notify prints a formatted message (bold green text) to stdout.
func (j jobLog) Notify(msg string, a ...interface{}) {
	msg = ANSIBoldGreen + fmt.Sprintf(msg, a...) + ANSIReset
	printStdout(msg)
}

// Error prints a formatted message (bold red text) to stderr.
func (j jobLog) Error(msg string, a ...interface{}) {
	msg = ANSIBoldRed + fmt.Sprintf(msg, a...) + ANSIReset
	printStderr(msg)
}

func printStdout(msg ...interface{}) {
	_, _ = fmt.Fprintln(os.Stdout, msg...)
}

func printStderr(msg ...interface{}) {
	_, _ = fmt.Fprintln(os.Stderr, msg...)
}
