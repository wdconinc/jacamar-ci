package logging

import (
	"encoding/json"
	"log"
	"log/syslog"
	"os"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

// NewLogger builds the appropriate Logger interface for the Jacamar-Auth application
// to interact with the identified logging capabilities. It is required that logging be
// enabled in the configuration before invoking. Note that at this time there only
// exists support for use of syslog.
func NewLogger(stage string, cfg configure.Configurer, req envparser.RequiredEnv) (Logger, error) {
	if !cfg.Auth().Logging.Enabled {
		return none{}, nil
	}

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

// context represents job details that should be associated with any system
// level logging (via Logger) that is done.
type context struct {
	// ID contains the GitLab CI job id.
	ID string `json:"jobid"`
	// Short contains the gitlab-runner identified short token.
	Short string `json:"runner-short"`
	// Name manages the associated valued provied to Jacamar via the configuration file.
	Name string `json:"jacamar-name,omitempty"`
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

// Debug logs to the system at a DEBUG level.
func (s system) Debug(msg string) {
	if err := s.logwriter.Debug(s.job.buildJSON(msg)); err != nil {
		log.Println("Error encountered during system logging:", err.Error())
	}
}

// Error logs to the system at a ERR level.
func (s system) Error(msg string) {
	if err := s.logwriter.Err(s.job.buildJSON(msg)); err != nil {
		log.Println("Error encountered during system logging:", err.Error())
	}
}

// Info logs to the system at an INFO level.
func (s system) Info(msg string) {
	if err := s.logwriter.Info(s.job.buildJSON(msg)); err != nil {
		log.Println("Error encountered during system logging:", err.Error())
	}
}

// Warning logs to the system at a WARN level.
func (s system) Warning(msg string) {
	if err := s.logwriter.Warning(s.job.buildJSON(msg)); err != nil {
		log.Println("Error encountered during system logging:", err.Error())
	}
}

type none struct{}

func (n none) Debug(msg string) {}

func (n none) Error(msg string) {}

func (n none) Info(msg string) {}

func (n none) Warning(msg string) {}
