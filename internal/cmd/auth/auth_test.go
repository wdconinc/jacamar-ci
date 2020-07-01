package auth

import (
	"errors"
	"os"
	"os/user"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_configure"
)

type authTests struct {
	c   arguments.ConcreteArgs
	opt configure.Auth

	cfg  *mock_configure.MockConfigurer
	auth *mock_authuser.MockAuthorized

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
	tests := map[string]authTests{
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
				assert.EqualError(t, err, "unable to parse runner environment: missing required variable CUSTOM_ENV_GITLAB_USER_LOGIN, this error is not caused by the configuration of your CI job and should be reported to the developer if it continues.")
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
				assert.Nil(t, ae.Runner, "Runner should not be set at this time")
			},
		},
		"config_exec stage, invalid user login": {
			c: arguments.ConcreteArgs{
				Config: &arguments.ConfigCmd{
					Configuration: "../../../test/testdata/auth_test_config.toml",
				},
			},
			mockEnvironment: func() {
				os.Setenv("CUSTOM_ENV_GITLAB_USER_LOGIN", "invaliduser123")
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "error encountered during user authorization, invaliduser123 cannot use this runner currently")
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
			buildEnv()
			defer removeEnv()
			if tt.mockEnvironment != nil {
				tt.mockEnvironment()
			}

			ae := &executors.AbstractExecutor{}
			_, err := abstractExecutor(ae, tt.c)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertAbstract != nil {
				tt.assertAbstract(t, ae)
			}
		})
	}
}

func Test_jacamarCmd(t *testing.T) {
	tests := []struct {
		name  string
		auth  configure.Auth
		stage string
		want  string
	}{
		{
			name: "source script defined in configuration, prepare stage",
			auth: configure.Auth{
				SourceScript: "/ci/profile",
			},
			stage: "prepare",
			want:  "source /ci/profile && exec jacamar prepare",
		}, {
			name: "jacamar path defined, cleanup stage",
			auth: configure.Auth{
				JacamarPath: "/bin",
			},
			stage: "cleanup",
			want:  "exec /bin/jacamar cleanup",
		}, {
			name:  "no configuration, run stage",
			auth:  configure.Auth{},
			stage: "run script sub-stage",
			want:  "exec jacamar run script sub-stage",
		}, {
			name: "source script and path defined, config stage",
			auth: configure.Auth{
				SourceScript: "/ci/profile",
				JacamarPath:  "/bin/jacamar",
			},
			stage: "config",
			want:  "source /ci/profile && exec /bin/jacamar config",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := jacamarCmd(tt.auth, tt.stage)

			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_runMechanism(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pass := mock_authuser.NewMockAuthorized(ctrl)
	pass.EXPECT().Username().Return("user").AnyTimes()
	pass.EXPECT().HomeDir().Return("/home/user").AnyTimes()
	pass.EXPECT().IntegerID().Return(1000, 1000, nil).AnyTimes()

	fail := mock_authuser.NewMockAuthorized(ctrl)
	fail.EXPECT().Username().Return("user").AnyTimes()
	fail.EXPECT().HomeDir().Return("/home/user").AnyTimes()
	fail.EXPECT().IntegerID().Return(1000, 1000, errors.New("simulated error")).AnyTimes()

	tests := map[string]authTests{
		"no configuration, valid default (standard) runner created": {
			opt:  configure.Auth{},
			auth: pass,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"authorization enabled but no run mechanism defined": {
			opt: configure.Auth{
				Enabled: true,
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "invalid runner configuration, run_mechanism must be defined in order to support the authorization process")
			},
		},
		"miss spelled run_mechanism in configuration with authorization enabled": {
			opt: configure.Auth{
				Enabled:      true,
				RunMechanism: "setgid",
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "invalid runner configuration, ensure supported run_mechanism is defined")
			},
		},
		"configuration, setuid run mechanism": {
			opt: configure.Auth{
				Enabled:      true,
				RunMechanism: "setuid",
			},
			auth: pass,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"configuration, setuid run mechanism, error encountered": {
			opt: configure.Auth{
				Enabled:      true,
				RunMechanism: "setuid",
			},
			auth: fail,
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"configuration, sudo run mechanism": {
			// TODO (paulbry) update once support for sudo finalized.
			opt: configure.Auth{
				Enabled:      true,
				RunMechanism: "sudo",
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "support for sudo run_mechanism not implemented at this time")
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			done := make(chan struct{})
			defer close(done)

			// TODO (paulbry) establish a plan for testing the resulting Runner interface,
			// at this time there isn't a clear method provided that will work across a range
			// of testing environments.
			_, err := newRunner(tt.opt, tt.auth, done)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

// Both the TestConcreteArgs_authError as well as TestConcreteArgs_runMechError realize
// very basic test cases on simply function. They are only here to enforce the desired
// functionality in avoiding exposing unknown error messages to the CI users.
func TestConcreteArgs_runMechError(t *testing.T) {
	msg := errors.New("full error message")
	t.Run("cleanup phase error, complete message", func(t *testing.T) {
		c := arguments.ConcreteArgs{
			Cleanup: &arguments.CleanupCmd{},
		}
		err := runMechError(c, msg, "")
		assert.EqualError(t, err, "error during runMechanism() creation, full error message")
	})

	t.Run("non-cleanup phase error, protected message", func(t *testing.T) {
		c := arguments.ConcreteArgs{
			Cleanup: nil,
		}
		err := runMechError(c, msg, "")
		assert.EqualError(t, err, "error encountered while attempting to initialize standard run mechanism")
	})
}

func TestConcreteArgs_authError(t *testing.T) {
	msg := errors.New("full error message")
	t.Run("cleanup phase error, complete message", func(t *testing.T) {
		c := arguments.ConcreteArgs{
			Cleanup: &arguments.CleanupCmd{},
		}
		err := authError(c, msg, "user")
		assert.EqualError(t, err, "error during NewValidUser() process, full error message")
	})

	t.Run("non-cleanup phase error, protected message", func(t *testing.T) {
		c := arguments.ConcreteArgs{
			Cleanup: nil,
		}
		err := authError(c, msg, "user")
		assert.EqualError(t, err, "error encountered during user authorization, user cannot use this runner currently")
	})
}

func Test_cleanupExec(t *testing.T) {
	type args struct {
		ae *executors.AbstractExecutor
	}
	tests := []struct {
		name string
		args args
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cleanupExec(tt.args.ae)
		})
	}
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
