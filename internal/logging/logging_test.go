package logging

import (
	"context"
	"log/slog"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
)

func Test_EstablishLogger(t *testing.T) {
	t.Run("observe write error", func(t *testing.T) {
		l := LogFile{
			file: "",
		}
		_, err := l.Write([]byte("Hello, World!"))

		assert.Error(t, err)
	})

	t.Run("discard", func(t *testing.T) {
		got := DiscardLogger()
		got.Debug("testing...")
	})

	req := envparser.RequiredEnv{
		JobID:       "123",
		RunnerShort: "short",
	}

	tests := map[string]struct {
		opts         configure.Options
		assertSysLog func(*testing.T, configure.Options, SysLog)
		assertError  func(*testing.T, error)
	}{

		"logging disabled": {
			opts: configure.Options{
				Auth: configure.Auth{
					Logging: configure.Logging{
						Disable:  true,
						Location: t.TempDir() + "/disabled.log",
					},
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertSysLog: func(t *testing.T, opts configure.Options, l SysLog) {
				_, err := os.Stat(opts.Auth.Logging.Location)
				assert.Error(t, err)
			},
		},
		"invalid logging level configured, revert to info": {
			opts: configure.Options{
				Auth: configure.Auth{
					Logging: configure.Logging{
						Level:    "invalid",
						Location: t.TempDir() + "/invalid_level.log",
					},
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertSysLog: func(t *testing.T, _ configure.Options, l SysLog) {
				assert.True(t, l.(logger).s.Enabled(context.TODO(), defaultLevel))
			},
		},
		"default system logging enabled": {
			opts: configure.Options{
				Auth: configure.Auth{
					Logging: configure.Logging{
						Level: "Debug",
					},
				},
				General: configure.General{
					Name: "test",
				},
			},
		},
		"target system logging": {
			opts: configure.Options{
				Auth: configure.Auth{
					Logging: configure.Logging{
						Level:   "Debug",
						Address: "tcp",
						Network: "localhost:1234",
					},
				},
				General: configure.General{
					Name: "test",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "unknown network")
			},
		},
		"logging to file with different levels": {
			opts: configure.Options{
				Auth: configure.Auth{
					Logging: configure.Logging{
						Level:    "warn",
						Location: t.TempDir() + "/level.log",
					},
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertSysLog: func(t *testing.T, opts configure.Options, l SysLog) {
				l.Infof("ci test info")
				l.Warnf("ci test warning")
				l.Errorf("ci test error")
				l.Debugf("ci test debug")

				f, err := os.ReadFile(opts.Auth.Logging.Location)
				assert.NoError(t, err, "error locating logging file")
				assert.Contains(t, string(f), "ci test warning")
				assert.Contains(t, string(f), "ci test warning")
				assert.NotContains(t, string(f), "ci test debug")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := EstablishLogger(glstages.CleanupExec, tt.opts, req)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertSysLog != nil {
				tt.assertSysLog(t, tt.opts, got)
			}
		})
	}
}

func Test_level(t *testing.T) {
	tests := map[string]struct {
		level string
		want  slog.Level
	}{
		"incorrect": {level: "incorrect", want: defaultLevel},
		"debug":     {level: "DEBUG", want: slog.LevelDebug},
		"info":      {level: "info", want: slog.LevelInfo},
		"warn":      {level: "warn", want: slog.LevelWarn},
		"error":     {level: "Error", want: slog.LevelError},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			logOpts := configure.Logging{
				Level: tt.level,
			}
			assert.Equalf(t, tt.want, level(logOpts), "loggingLevel(%v)", tt.level)
		})
	}
}
