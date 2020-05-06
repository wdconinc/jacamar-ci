package logger

import (
	"fmt"
	"os"
)

// Using the same codes as upstream GitLab
const (
	ANSIBoldRed   = "\033[31;1m" // Error
	ANSIBoldGreen = "\033[32;1m" // Notify
	ANSIYellow    = "\033[0;33m" // Warning
	ANSIReset     = "\033[0;m"
	ANSIClear     = "\033[0K"
)

// Stdout prints a message (no color) to stdout.
func Stdout(msg string, a ...interface{}) {
	msg = fmt.Sprintf(msg, a...)
	printStdout(msg)
}

// Stderr prints a message (no color) to stderr.
func Stderr(msg string, a ...interface{}) {
	msg = fmt.Sprintf(msg, a...)
	printStderr(msg)
}

// Warn prints a message (yellow text) to stdout.
func Warn(msg string, a ...interface{}) {
	msg = ANSIYellow + fmt.Sprintf(msg, a...) + ANSIReset
	printStdout(msg)
}

// Notify printer a message (bold green text) to stdout.
func Notify(msg string, a ...interface{}) {
	msg = ANSIBoldGreen + fmt.Sprintf(msg, a...) + ANSIReset
	printStdout(msg)
}

// Error prints a message (bold red text) to stderr.
func Error(msg string, a ...interface{}) {
	msg = ANSIBoldRed + fmt.Sprintf(msg, a...) + ANSIReset
	printStderr(msg)
}

func printStdout(msg string) {
	fmt.Fprintln(os.Stdout, msg)
}

func printStderr(msg string) {
	fmt.Fprintln(os.Stderr, msg)
}
