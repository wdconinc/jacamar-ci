// Package logging maintins interface for two core supproted types of logging
// that occur within Jacamar. First is communication with the job log that is
// handled via a Messenger. Secondly is the optionally configured system
// logging that is provided via the Logger.
package logging

import (
	"encoding/json"
	"fmt"
	"log"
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

// Messenger is the interface to conveying key user information to the
// current CI job log via stdout/stderr to the GitLab runner. Messages
// of sufficient lever can be wrapped in appropriate ANSI characters to
// increase visibility to the user.
type Messenger interface {
	// Stdout prints a message (no color) to stdout.
	Stdout(string, ...interface{})
	// Stderr prints a message (no color) to stderr.
	Stderr(string, ...interface{})
	// Warn prints a message (yellow text) to stdout.
	Warn(string, ...interface{})
	// Notify printer a message (bold green text) to stdout.
	Notify(string, ...interface{})
	// Error prints a message (bold red text) to stderr.
	Error(string, ...interface{})
}

type jobLog struct{}

func (j jobLog) Stdout(msg string, a ...interface{}) {
	msg = fmt.Sprintf(msg, a...)
	printStdout(msg)
}

func (j jobLog) Stderr(msg string, a ...interface{}) {
	msg = fmt.Sprintf(msg, a...)
	printStderr(msg)
}

func (j jobLog) Warn(msg string, a ...interface{}) {
	msg = ANSIYellow + fmt.Sprintf(msg, a...) + ANSIReset
	printStdout(msg)
}

func (j jobLog) Notify(msg string, a ...interface{}) {
	msg = ANSIBoldGreen + fmt.Sprintf(msg, a...) + ANSIReset
	printStdout(msg)
}

func (j jobLog) Error(msg string, a ...interface{}) {
	msg = ANSIBoldRed + fmt.Sprintf(msg, a...) + ANSIReset
	printStderr(msg)
}

func printStdout(msg string) {
	fmt.Fprintln(os.Stdout, msg)
}

func printStderr(msg string) {
	fmt.Fprintln(os.Stderr, msg)
}

// NewMessenger generates a functional Messenger interface that should be used
// to convey details/messages to the job log.
func NewMessenger() Messenger {
	// We currently do not surface any options that would influence this process.
	return jobLog{}
}

// Logger is the interface for interacting the with the configured system logger.
// Any message conveyed to the interface will be provided sufficient context prior
// to logging.
type Logger interface {
	// Info logs to the system at an INFO level.
	Info(string)
	// Warning logs to the system at a WARN level.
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
	if err := s.logwriter.Info(s.job.buildJSON(msg)); err != nil {
		// Revert to default logging, do not expose information.
		log.Println("Error encountered during system logging:", err.Error())
	}
}

func (s system) Warning(msg string) {
	if err := s.logwriter.Warning(s.job.buildJSON(msg)); err != nil {
		// Revert to default logging, do not expose information.
		log.Println("Error encountered during system logging:", err.Error())
	}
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
			Name:     cfg.General().Name,
			Stage:    stage,
			Hostname: host,
		},
	}, nil
}
