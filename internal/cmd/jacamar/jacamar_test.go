package jacamar

import (
	"os"
	"os/user"
	"testing"

	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_configure"
)

type jacamarTests struct {
	c   arguments.ConcreteArgs
	env envparser.ExecutorEnv
	opt configure.Auth
	ae  *executors.AbstractExecutor

	cfg  *mock_configure.MockConfigurer
	auth *mock_authuser.MockAuthorized

	mockEnvironment   func()
	assertError       func(*testing.T, error)
	assertAbstract    func(*testing.T, *executors.AbstractExecutor)
	assertEnvironment func(*testing.T)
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

func Test_abstractExecutor(t *testing.T) {
	tests := map[string]jacamarTests{
		"config_exec stage, invalid configuration file": {
			c: arguments.ConcreteArgs{
				Config: &arguments.ConfigCmd{
					Configuration: "../../../test/testdata/invalid_marshel_config.toml",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unable to load configuration file (--configuration): error executing DecodeReader(), toml: cannot load TOML value of type int64 into a Go string")
			},
		},
		"config_exec stage, invalid environment": {
			c: arguments.ConcreteArgs{
				Config: &arguments.ConfigCmd{
					Configuration: "../../../test/testdata/auth_test_config.toml",
				},
			},
			mockEnvironment: func() {
				os.Unsetenv("CUSTOM_ENV_GITLAB_USER_LOGIN")
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unable to parse runner environment: missing required variable CUSTOM_ENV_GITLAB_USER_LOGIN, this error is not caused by the configuration of your CI job, verify the build of GitLab meets the Jacamar requirements.")
			},
			assertAbstract: func(t *testing.T, ae *executors.AbstractExecutor) {
				assert.Nil(t, ae)
			},
		},
		"config_exec stage, valid exectors generated": {
			c: arguments.ConcreteArgs{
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
				assert.NotNil(t, ae.Runner, "Runner should be set at this time")
			},
		},
		"config_exec stage, invalid user login": {
			// This will simulate an error with a incorrect user provided by stage
			// but would only really be seen when auth is not enabled.
			c: arguments.ConcreteArgs{
				Config: &arguments.ConfigCmd{
					Configuration: "../../../test/testdata/auth_test_config.toml",
				},
			},
			mockEnvironment: func() {
				os.Setenv("CUSTOM_ENV_GITLAB_USER_LOGIN", "invaliduser123")
			},
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"clean_exec stage, no configuration state provided": {
			c: arguments.ConcreteArgs{
				Cleanup: &arguments.CleanupCmd{},
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unable to load configuration file (--configuration): missing configuration, expected in runner environment (JACAMAR_CI_CONFIG_STR)")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			done := make(chan struct{})
			defer close(done)

			buildEnv()
			defer removeEnv()
			if tt.mockEnvironment != nil {
				tt.mockEnvironment()
			}

			got, err := abstractExecutor(tt.c, done)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertAbstract != nil {
				tt.assertAbstract(t, got)
			}
		})
	}
}

func init() {
	tarEnv = map[string]string{
		"TRUSTED_CI_CONCURRENT_PROJECT_ID": "0",
		"TRUSTED_CI_JOB_ID":                "123",
		"TRUSTED_CI_JOB_TOKEN":             "T0k3n",
		"TRUSTED_CI_RUNNER_SHORT_TOKEN":    "abc",
		"CUSTOM_ENV_CI_PROJECT_PATH_SLUG":  "group/project",
		"CUSTOM_ENV_GITLAB_USER_LOGIN":     "user",
		"TRUSTED_CI_SERVER_URL":            "gitlab.url",
		"TRUSTED_CI_BUILDS_DIR":            "/ci/builds",
		"TRUSTED_CI_CACHE_DIR":             "/ci/cache",
	}
	curUser, _ = user.Current()

	// Enforce expected permissions.
	os.Chmod("../../../test/testdata/auth_test_config.toml", 0600)
	os.Chmod("../../../test/testdata/invalid_marshel_config.toml", 0600)
}
