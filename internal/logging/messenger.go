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

// Stdout prints a message (no color) to stdout.
func (j jobLog) Stdout(a ...interface{}) {
	printStdout(a...)
}

// Stderr prints a message (no color) to stderr.
func (j jobLog) Stderr(a ...interface{}) {
	printStderr(a...)
}

// Warn prints a message (yellow text) to stdout.
func (j jobLog) Warn(msg string, a ...interface{}) {
	msg = ANSIYellow + fmt.Sprintf(msg, a...) + ANSIReset
	printStdout(msg)
}

// Notify printer a message (bold green text) to stdout.
func (j jobLog) Notify(msg string, a ...interface{}) {
	msg = ANSIBoldGreen + fmt.Sprintf(msg, a...) + ANSIReset
	printStdout(msg)
}

// Error prints a message (bold red text) to stderr.
func (j jobLog) Error(msg string, a ...interface{}) {
	msg = ANSIBoldRed + fmt.Sprintf(msg, a...) + ANSIReset
	printStderr(msg)
}

func printStdout(msg ...interface{}) {
	fmt.Fprintln(os.Stdout, msg...)
}

func printStderr(msg ...interface{}) {
	fmt.Fprintln(os.Stderr, msg...)
}
