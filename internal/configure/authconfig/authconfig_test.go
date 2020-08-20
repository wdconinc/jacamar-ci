package authconfig

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
)

var fullOptions, prepOptions configure.Options

func TestNewAuthConfig(t *testing.T) {
	validCfg := "../../../test/testdata/valid_auth_config.toml"
	if err := os.Chmod(validCfg, 0600); err != nil {
		t.Errorf("error during test preparation: %w", err)
	}

	t.Run("Complete/valid auth config file", func(t *testing.T) {
		cfg, err := NewAuthConfig(validCfg)
		assert.Nil(t, err)
		assert.Equal(t, fullOptions, cfg.Options())
		assert.Equal(t, fullOptions.Auth, cfg.Auth())
		assert.Equal(t, fullOptions.General, cfg.General())
		assert.Equal(t, fullOptions.Batch, cfg.Batch())

		contents, err := cfg.PrepareState(true)
		assert.NoError(t, err, "PrepareState()")
		assert.NotNil(t, contents, "PrepareState()")

		os.Setenv(configure.EnvVariable, contents)
	})

	t.Run("Complete/valid auth config contents", func(t *testing.T) {
		got, err := NewAuthConfig(configure.EnvVariable)
		assert.NoError(t, err)
		assert.Equal(t, prepOptions, got.Options())
	})

	t.Run("Missing configuration file", func(t *testing.T) {
		_, err := NewAuthConfig("/not/a/valid/file.toml")
		assert.Error(t, err)
	})

	t.Run("Invalid configuration", func(t *testing.T) {
		os.Setenv(configure.EnvVariable, "[]")
		_, err := NewAuthConfig(configure.EnvVariable)
		assert.Error(t, err)
	})
}

func Test_verifyPermissions(t *testing.T) {
	permFile := "/var/tmp/permissions.toml"
	file, _ := os.Create(permFile)
	if err := os.Chmod(permFile, 0606); err != nil {
		t.Errorf("error during test preparation: %w", err)
	}
	file.Close()
	defer os.Remove(permFile)

	t.Run("Invalid file permissions", func(t *testing.T) {
		err := verifyPermissions(permFile)
		assert.NotNil(t, err)
	})
}

func init() {
	fullOptions = configure.Options{
		General: configure.General{
			Name:       "Complete config",
			Executor:   "batch",
			RetainLogs: true,
			DataDir:    "/ecp",
		},
		Auth: configure.Auth{
			Enabled:        true,
			Downscope:      "setuid",
			MaxEnvChars:    10000,
			UserAllowlist:  []string{"u1"},
			UserBlocklist:  []string{"g1", "g2"},
			GroupAllowlist: []string{"u2"},
			GroupBlocklist: []string{"g3"},
			ShellAllowlist: []string{"/bin/bash"},
			RunAs: configure.RunAs{
				Enabled:          true,
				ValidationScript: "valid.bash",
				RunAsVariable:    "RUNAS",
			},
		},
		Batch: configure.Batch{
			ArgumentsVariable: "SCHEDULER_PARAMETERS",
			CommandDelay:      "30s",
			NFSTimeout:        "1m",
		},
	}

	prepOptions = configure.Options{
		General: fullOptions.General,
		Batch:   fullOptions.Batch,
		Auth: configure.Auth{
			MaxEnvChars: 10000,
		},
	}
}
