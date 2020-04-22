/*
	Add LICENSE details

	Package logger ???
	TODO (paulbry) document
*/

package logger

import (
	"fmt"
	"os"
	"strings"
)

// Using the same codes as upstream GitLab
const (
	ANSIBoldRed   = "\033[31;1m" // Error
	ANSIBoldGreen = "\033[32;1m" // Notify
	ANSIYellow    = "\033[0;33m" // Warning
	ANSIReset     = "\033[0;m"
	ANSIClear     = "\033[0K"
	envPrefix     = "RUNNER_LOGGING_PREFIX"
)

var logCode string

// Standard prints a message (no color) to stdout.
func Standard(msg string, a ...interface{}) {
	msg = fmt.Sprintf(msg, a...)
	printStdout(msg)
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

// LogWarn prints a message to stderr that will only be seen by the custom executor
// and integrated into the system logging at a warning level.
func LogWarn(msg string, a ...interface{}) {
	var sb strings.Builder
	// TODO (paulbry) finalize logging
	sb.WriteString(fmt.Sprintf("[[%s-WARN]] ", logCode))
	sb.WriteString(fmt.Sprintf(msg, a...))
	printStderr(sb.String())
}

// LogInfo prints a message to stderr that will only be seen by the custom executor
// and integrated into the system logging at a info level.
func LogInfo(msg string, a ...interface{}) {
	var sb strings.Builder
	// TODO (paulbry) finalize logging
	sb.WriteString(fmt.Sprintf("[[%s-INFO]] ", logCode))
	sb.WriteString(fmt.Sprintf(msg, a...))
	printStderr(sb.String())
}

// LogDebug prints a message to stderr that will only be seen by the custom executor
// and integrated into the system logging at a debug level.
func LogDebug(msg string, a ...interface{}) {
	var sb strings.Builder
	// TODO (paulbry) finalize logging
	sb.WriteString(fmt.Sprintf("[[%s-DEBUG]] ", logCode))
	sb.WriteString(fmt.Sprintf(msg, a...))
	printStderr(sb.String())
}

// LogError prints a message to stderr that will only be seen by the custom executor
// and integrated into the system logging at a error level.
func LogError(msg string, a ...interface{}) {
	var sb strings.Builder
	// TODO (paulbry) finalize logging
	sb.WriteString(fmt.Sprintf("[[%s-ERROR]] ", logCode))
	sb.WriteString(fmt.Sprintf(msg, a...))
	printStderr(sb.String())
}

func printStdout(msg string) {
	fmt.Fprintln(os.Stdout, msg)
}

func printStderr(msg string) {
	fmt.Fprintln(os.Stderr, msg)
}

func init() {
	logCode = os.Getenv(envPrefix)
}
