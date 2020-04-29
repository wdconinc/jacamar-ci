package execconfig

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.com/ecp-ci/hpc-executor/internal/configure"
)

var fullOptions configure.Options

func TestNewExecConfig(t *testing.T) {
	validCfg := "../../../test/testdata/valid_exec_config.toml"
	if err := os.Chmod(validCfg, 0600); err != nil {
		t.Errorf("error during test prepartion: %w", err)
	}

	t.Run("Complete/valid auth config file", func(t *testing.T) {
		cfg, err := NewExecConfig(validCfg)
		assert.Nil(t, err)
		assert.Equal(t, fullOptions, cfg.Options())
		assert.Equal(t, fullOptions.Auth, cfg.Auth())
		assert.Equal(t, fullOptions.General, cfg.General())
		assert.Equal(t, fullOptions.Batch, cfg.Batch())

		contents, err := cfg.PrepareState()
		assert.Nil(t, err, "PrepareState()")
		assert.NotNil(t, contents, "PrepareState()")
		os.Setenv(configure.EnvVariable, contents)
	})

	t.Run("Complete/valid auth config contents", func(t *testing.T) {
		got, err := NewExecConfig(configure.EnvVariable)
		assert.Nil(t, err)
		assert.Equal(t, fullOptions, got.Options())
	})

	t.Run("Missing configuration file", func(t *testing.T) {
		_, err := NewExecConfig("/not/a/valid/file.toml")
		assert.NotNil(t, err)
	})

	t.Run("Invalid configuration", func(t *testing.T) {
		os.Setenv(configure.EnvVariable, "[]")
		_, err := NewExecConfig(configure.EnvVariable)
		assert.NotNil(t, err)
	})

}

func init() {
	fullOptions = configure.Options{
		General: configure.General{
			Name:         "Complete config",
			Executor:     "batch",
			RunMechanism: "setuid",
			RetainLogs:   true,
		},
		Batch: configure.Batch{
			ArgumentsVariable: "SCHEDULER_PARAMETERS",
			AccountingLogs:    "/logs",
			CommandDelay:      "30s",
			NFSTimeout:        "1m",
		},
	}
}
