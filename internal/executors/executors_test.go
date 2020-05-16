package executors

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_executors"
)

type executorsTests struct {
	auth        *mock_authuser.MockAuthorized
	cfg         *mock_configure.MockConfigurer
	env         envparser.ExecutorEnv
	scriptpath  string
	execoptions string

	exec mock_executors.MockExecutor

	assertError  func(t *testing.T, err error)
	assertMap    func(t *testing.T, m map[string]string)
	assertString func(t *testing.T, s string)
}

func validAuth(ctrl *gomock.Controller) *mock_authuser.MockAuthorized {
	m := mock_authuser.NewMockAuthorized(ctrl)
	m.EXPECT().BuildState().Return(envparser.StatefulEnv{
		Username:  "user",
		BaseDir:   "/base",
		BuildsDir: "/builds",
		CacheDir:  "/cache",
		ScriptDir: "/script",
	}).AnyTimes()
	m.EXPECT().BuildsDir().Return("/builds").AnyTimes()
	m.EXPECT().CacheDir().Return("/cache").AnyTimes()
	m.EXPECT().PrepareNotification().Return("Running as ...\n").AnyTimes()
	return m
}

func emptyAuth(ctrl *gomock.Controller) *mock_authuser.MockAuthorized {
	m := mock_authuser.NewMockAuthorized(ctrl)
	m.EXPECT().BuildState().Return(envparser.StatefulEnv{}).AnyTimes()
	return m
}

func Test_configJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	host, _ := os.Hostname()

	tests := map[string]executorsTests{
		"unable to buildState with authorized interface": {
			auth: emptyAuth(ctrl),
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"valid job state identified and return (JSON)": {
			auth:        validAuth(ctrl),
			execoptions: "toml",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, fmt.Sprintf("{\"builds_dir\":\"/builds\",\"cache_dir\":\"/cache\",\"builds_dir_is_shared\":true,\"hostname\":\"%s\",\"stateful_env\":{\"JACAMAR_CI_AUTH_USERNAME\":\"user\",\"JACAMAR_CI_BASE_DIR\":\"/base\",\"JACAMAR_CI_BUILDS_DIR\":\"/builds\",\"JACAMAR_CI_CACHE_DIR\":\"/cache\",\"JACAMAR_CI_CONFIG_STR\":\"toml\",\"JACAMAR_CI_SCRIPT_DIR\":\"/script\"}}", host), s)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			a := &AbstractExecutor{
				Auth:        tt.auth,
				ExecOptions: tt.execoptions,
			}

			got, err := a.configJSON()

			if tt.assertString != nil {
				tt.assertString(t, got)
			}

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func Test_buildState(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tests := map[string]executorsTests{
		"missing stateful environment variable": {
			auth: emptyAuth(ctrl),
			assertError: func(t *testing.T, err error) {
				assert.Equal(t, "unable to identify required stateful variable JACAMAR_CI_AUTH_USERNAME", err.Error())
			},
			assertMap: func(t *testing.T, m map[string]string) {
				assert.Equal(t, 0, len(m))
			},
		},
		"valid stateful environment": {
			auth: validAuth(ctrl),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertMap: func(t *testing.T, m map[string]string) {
				e := map[string]string{"JACAMAR_CI_AUTH_USERNAME": "user", "JACAMAR_CI_BASE_DIR": "/base", "JACAMAR_CI_BUILDS_DIR": "/builds", "JACAMAR_CI_CACHE_DIR": "/cache", "JACAMAR_CI_SCRIPT_DIR": "/script"}
				assert.Equal(t, e, m)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := buildState(tt.auth)

			if tt.assertMap != nil {
				tt.assertMap(t, got)
			}

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func Test_printPrepareMessage(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	c := mock_configure.NewMockConfigurer(ctrl)
	c.EXPECT().General().Return(configure.General{Executor: "test"})

	tests := map[string]executorsTests{
		"building prepare message": {
			auth: validAuth(ctrl),
			cfg:  c,
			assertString: func(t *testing.T, s string) {
				assert.True(t, strings.HasPrefix(s, "Targeting test execution\nRunning as ...\nLocal time:"), "check prefix for message structure")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			a := &AbstractExecutor{
				Auth: tt.auth,
				Cfg:  tt.cfg,
			}
			got := a.printPrepareMessage()

			if tt.assertString != nil {
				tt.assertString(t, got)
			}
		})
	}
}
