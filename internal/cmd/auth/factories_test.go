package auth

import (
	"errors"
	"os"
	"os/user"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_configure"
)

type factoryTests struct {
	c    ConcreteArgs
	env  envparser.ExecutorEnv
	done chan bool

	cfg  mock_configure.MockConfigurer
	auth mock_authuser.MockAuthorized

	mockEnvironment func()
	assertError     func(*testing.T, error)
	assertAbstract  func(*testing.T, *executors.AbstractExecutor)
}

var tarEnv map[string]string
var curUser *user.User

func buildEnv() {
	for k, v := range tarEnv {
		os.Setenv(k, v)
	}
	os.Setenv("CUSTOM_ENV_GITLAB_USER_LOGIN", curUser.Username)
}

func removeEnv() {
	for k := range tarEnv {
		os.Unsetenv(k)
	}
}

func TestConcreteArgs_abstractExecutor(t *testing.T) {
	tests := map[string]factoryTests{
		"config_exec stage, invalid configuration file": {
			c: ConcreteArgs{
				Config: &arguments.ConfigCmd{
					Configuration: "../../../test/testdata/invalid_marshel_config.toml",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "Unable to load configuration file (--configuration): error executing DecodeReader(), toml: cannot load TOML value of type int64 into a Go string")
			},
		},
		"config_exec stage, invalid environment": {
			c: ConcreteArgs{
				Config: &arguments.ConfigCmd{
					Configuration: "../../../test/testdata/auth_test_config.toml",
				},
			},
			mockEnvironment: func() {
				os.Unsetenv("CUSTOM_ENV_GITLAB_USER_LOGIN")
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "Unable to parse runner environment: failure to load environment provided by custom executor, missing required variable CUSTOM_ENV_GITLAB_USER_LOGIN")
			},
			assertAbstract: func(t *testing.T, ae *executors.AbstractExecutor) {
				assert.Nil(t, ae)
			},
		},
		"config_exec stage, valid exectors generated": {
			c: ConcreteArgs{
				Config: &arguments.ConfigCmd{
					Configuration: "../../../test/testdata/auth_test_config.toml",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertAbstract: func(t *testing.T, ae *executors.AbstractExecutor) {
				assert.Equal(t, "Auth test config", ae.Cfg.General().Name)
				assert.Equal(t, "0", ae.Env.RequiredEnv.ConcurrentID)
				assert.Equal(t, curUser.Username, ae.Auth.Username())
				assert.Nil(t, ae.Runner, "Runner should not be set at this time")
			},
		},
		"config_exec stage, invalid user login": {
			c: ConcreteArgs{
				Config: &arguments.ConfigCmd{
					Configuration: "../../../test/testdata/auth_test_config.toml",
				},
			},
			mockEnvironment: func() {
				os.Setenv("CUSTOM_ENV_GITLAB_USER_LOGIN", "invaliduser123")
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "Error encountered during user authorization, invaliduser123 cannot use this runner currently")
			},
		},
		"clean_exec stage, no configuration state provided": {
			c: ConcreteArgs{
				Cleanup: &arguments.CleanupCmd{},
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "Unable to load configuration file (--configuration): missing configuration, expected in runner environment (JACAMAR_CI_CONFIG_STR)")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			buildEnv()
			defer removeEnv()
			if tt.mockEnvironment != nil {
				tt.mockEnvironment()
			}

			got, err := tt.c.abstractExecutor()

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertAbstract != nil {
				tt.assertAbstract(t, got)
			}
		})
	}
}

// Both the TestConcreteArgs_authError as well as TestConcreteArgs_runMechError realize
// very basic test cases on simply function. They are only here to enforce the desired
// functionality in avoiding exposing unknown error messages to the CI users.
func TestConcreteArgs_authError(t *testing.T) {
	msg := errors.New("full error message")
	t.Run("cleanup phase error, complete message", func(t *testing.T) {
		c := ConcreteArgs{
			Cleanup: &arguments.CleanupCmd{},
		}
		err := c.authError(msg, "user")
		assert.EqualError(t, err, "error during NewValidUser() process, full error message")
	})

	t.Run("non-cleanup phase error, protected message", func(t *testing.T) {
		c := ConcreteArgs{
			Cleanup: nil,
		}
		err := c.authError(msg, "user")
		assert.EqualError(t, err, "Error encountered during user authorization, user cannot use this runner currently")
	})
}

func TestConcreteArgs_runMechError(t *testing.T) {
	msg := errors.New("full error message")
	t.Run("cleanup phase error, complete message", func(t *testing.T) {
		c := ConcreteArgs{
			Cleanup: &arguments.CleanupCmd{},
		}
		err := c.runMechError(msg, "")
		assert.EqualError(t, err, "error during runMechanism() creation, full error message")
	})

	t.Run("non-cleanup phase error, protected message", func(t *testing.T) {
		c := ConcreteArgs{
			Cleanup: nil,
		}
		err := c.runMechError(msg, "")
		assert.EqualError(t, err, "Error encountered while attempting to initialize standard run mechanism")
	})
}

func init() {
	tarEnv = map[string]string{
		"CUSTOM_ENV_CI_CONCURRENT_PROJECT_ID": "0",
		"CUSTOM_ENV_CI_PROJECT_PATH_SLUG":     "group/project",
		"CUSTOM_ENV_CI_RUNNER_SHORT_TOKEN":    "T0k3n",
		"CUSTOM_ENV_GITLAB_USER_LOGIN":        "user",
		"CUSTOM_ENV_CI_JOB_ID":                "123",
	}
	curUser, _ = user.Current()

	// Enforce expected permissions.
	os.Chmod("../../../test/testdata/auth_test_config.toml", 0600)
	os.Chmod("../../../test/testdata/invalid_marshel_config.toml", 0600)
}
