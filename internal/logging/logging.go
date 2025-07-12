// Package logging maintains interface for two core supported types of logging
// that occur within Jacamar. First is communication with the job log that is
// handled via a Messenger. Secondly is the optionally configured system
// logging that is provided via the Logger. Any system logging is targeted at
// a privileged user with Jacamar-Auth.
package logging

import (
	"fmt"
	"io"
	"log/slog"
	"log/syslog"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
)

const (
	defaultLevel = slog.LevelInfo
	loggerTag    = "jacamar-auth"
)

type SysLog interface {
	Debug(msg string)
	Debugf(format string, args ...any)
	Info(msg string)
	Infof(format string, args ...any)
	Warn(msg string)
	Warnf(format string, args ...any)
	Error(msg string)
	Errorf(format string, args ...any)
}

// EstablishLogger uses a combination of known/trusted environmental context coupled with
// administrator configuration to establish rules for Logrus.
func EstablishLogger(
	stage glstages.Stage,
	opts configure.Options,
	req envparser.RequiredEnv,
) (SysLog, error) {
	hOpts := &slog.HandlerOptions{Level: level(opts.Auth.Logging)}
	if opts.Auth.Logging.Disable {
		return logger{
			s: slog.New(slog.DiscardHandler),
		}, nil
	}

	w, err := writer(opts.Auth.Logging)
	if err != nil {
		return nil, err
	}

	fields := fields(stage, opts, req)

	return logger{
		s: slog.New(slog.NewJSONHandler(w, hOpts).WithAttrs(fields)),
	}, nil
}

// DiscardLogger is a helper function that creates a valid SysLog interface
// in which all output is simply discarded.
func DiscardLogger() SysLog {
	opts := configure.Options{
		Auth: configure.Auth{
			Logging: configure.Logging{
				Disable: true,
			},
		},
	}
	sysLog, _ := EstablishLogger("discard", opts, envparser.RequiredEnv{})

	return sysLog
}

//

type logger struct {
	s *slog.Logger
}

func (l logger) Debug(msg string) {
	l.s.Debug(msg)
}

func (l logger) Debugf(format string, args ...any) {
	l.Debug(fmt.Sprintf(format, args...))
}

func (l logger) Info(msg string) {
	l.s.Info(msg)
}

func (l logger) Infof(format string, args ...any) {
	l.Info(fmt.Sprintf(format, args...))
}

func (l logger) Warn(msg string) {
	l.s.Warn(msg)
}

func (l logger) Warnf(format string, args ...any) {
	l.Warn(fmt.Sprintf(format, args...))
}

func (l logger) Error(msg string) {
	l.s.Error(msg)
}

func (l logger) Errorf(format string, args ...any) {
	l.Error(fmt.Sprintf(format, args...))
}

//

type LogFile struct {
	file string
}

func (l LogFile) Write(p []byte) (n int, err error) {
	f, err := os.OpenFile(l.file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, logPermissions)
	if err != nil {
		return 0, err
	}
	defer func() { _ = f.Close() }()

	return f.Write(p)
}

//

func writer(logOpts configure.Logging) (io.Writer, error) {
	if logOpts.Location == "syslog" || logOpts.Location == "" {
		if logOpts.Address != "" {
			return syslog.Dial(
				logOpts.Network,
				logOpts.Address,
				syslog.LOG_DEBUG,
				loggerTag,
			)
		}

		return syslog.New(syslog.LOG_DEBUG, loggerTag)
	}

	filePath := filepath.Clean(logOpts.Location)

	return LogFile{file: filePath}, nil
}

func level(logOpts configure.Logging) slog.Level {
	cfgLevel := logOpts.CorrectedLevel
	if cfgLevel == "" {
		// Due to a documentation issue that has been present for an extensive
		// period of time we should support both configuration to avoid
		// additional breaking changes.
		cfgLevel = logOpts.Level
	}

	switch strings.ToLower(cfgLevel) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return defaultLevel
	}
}

func fields(
	stage glstages.Stage,
	opts configure.Options,
	req envparser.RequiredEnv,
) []slog.Attr {
	// JobID validated as number in earlier steps.
	jobID, _ := strconv.Atoi(req.JobID)

	f := []slog.Attr{
		slog.Int("job", jobID),
		slog.String("runner", req.RunnerShort),
		slog.String("stage", string(stage)),
		slog.Int("processID", os.Getpid()),
	}

	if opts.General.Name != "" {
		f = append(f, slog.String("jacamar-name", opts.General.Name))
	}

	host, err := os.Hostname()
	if err == nil {
		// Failure to identify hostname should not result in a job failure.
		f = append(f, slog.String("hostname", host))
	}

	return f
}
