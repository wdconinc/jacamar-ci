package executors

import (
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
