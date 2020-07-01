package logger

import (
	"encoding/json"
	"fmt"
	"log/syslog"
	"os"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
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

type Logger interface {
	Info(string)
	Warning(string)
}

type context struct {
	// ID contains the GitLab CI job id.
	ID string `json:"jobid"`
	// Short contains the gitlab-runner identified short token.
	Short string `json:"runner-short"`
	// Name manages the associated valued provied to Jacamar via the configuration file.
	Name string `json:"jacamar-name"`
	// Stage contains the currently running custom executor CI job stage.
	Stage string `json:"ci-stage"`
	// Hostname contains the kernel reported host when auth is taking place.
	Hostname string `json:"hostname"`
}

func (c context) buildJSON(msg string) string {
	resp, err := json.Marshal(c)
	if err != nil {
		return strings.Join([]string{"{\"", msg, "\":{\"syserror\":\"unable to marshel job context\"}"}, "")
	}
	return strings.Join([]string{"{\"", msg, "\":", string(resp), "}"}, "")
}

type system struct {
	logwriter *syslog.Writer
	job       context
}

func (s system) Info(msg string) {
	s.logwriter.Info(s.job.buildJSON(msg))
}

func (s system) Warning(msg string) {
	s.logwriter.Warning(s.job.buildJSON(msg))
}

// NewLogger builds the appropriate Logger interface for the Jacamar-Auth application
// to interact with the identified logging capabilities. It is required that logging be
// enabled in the configuration before invoking. Note that at this time there only
// exists support for use of syslog.
func NewLogger(stage string, cfg configure.Configurer, req envparser.RequiredEnv) (Logger, error) {
	logwriter, err := syslog.New(syslog.LOG_INFO, "jacamar-auth")
	if err != nil {
		return system{}, err
	}

	host, err := os.Hostname()
	if err != nil {
		// Failure to identify hostname should not result in a job failure?
		host = "unknown"
	}

	return system{
		logwriter: logwriter,
		job: context{
			ID:       req.JobID,
			Short:    req.RunnerShortToken,
			Name:     cfg.General().Name,
			Stage:    stage,
			Hostname: host,
		},
	}, nil
}
