package authuser

import (
	"os/user"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_configure"
)

var testRedEnv envparser.RequiredEnv
var currentUsr *user.User

func Test_Authorized_Interface(t *testing.T) {
	u := UserContext{
		username:  "username",
		homeDir:   "homeDir",
		uid:       "1000",
		gid:       "1000",
		baseDir:   "baseDir",
		buildsDir: "buildsDir",
		cacheDir:  "cacheDir",
		scriptDir: "scriptDir",
	}

	assert.Equal(t, "username", u.Username(), "Username()")
	assert.Equal(t, "homeDir", u.HomeDir(), "HomeDir()")
	assert.Equal(t, "baseDir", u.BaseDir(), "BaseDir()")
	assert.Equal(t, "buildsDir", u.BuildsDir(), "BuildsDir()")
	assert.Equal(t, "cacheDir", u.CacheDir(), "CacheDir()")
	assert.Equal(t, "scriptDir", u.ScriptDir(), "ScriptDir()")
	assert.Equal(t, envparser.StatefulEnv{
		BaseDir:     "baseDir",
		BuildsDir:   "buildsDir",
		CacheDir:    "cacheDir",
		RequestUser: "",
		ScriptDir:   "scriptDir",
		SharedGroup: "",
		Username:    "username",
	}, u.BuildState(), "BuildState()")
	assert.Equal(t, "Running as username UID: 1000 GID: 1000\n", u.PrepareNotification(), "PrepareNotification()")
}

func Test_CurrentUser(t *testing.T) {
	// At this time the CurrentUser function should simply defere to calling the
	// associated method in the user package. Enforce this until future changes may be made.
	sysUsr, sysErr := user.Current()
	usr, err := CurrentUser()

	assert.Equal(t, sysUsr, usr)
	assert.Equal(t, sysErr, err)
}

func buildMockFullCfg(ctrl *gomock.Controller) *mock_configure.MockConfigurer {
	m := mock_configure.NewMockConfigurer(ctrl)
	m.EXPECT().Auth().Return(configure.Auth{
		Enabled:        true,
		UserAllowlist:  []string{"u1", "u4", "u8"},
		UserBlocklist:  []string{"u3", "u4", "u8"},
		GroupAllowlist: []string{"g2", "g5", "g8"},
		GroupBlocklist: []string{"g7", "g8"},
	}).AnyTimes()
	m.EXPECT().General().Return(configure.General{
		DataDir: "/ci",
	}).AnyTimes()

	return m
}

func buildMockMinCfg(ctrl *gomock.Controller) *mock_configure.MockConfigurer {
	m := mock_configure.NewMockConfigurer(ctrl)
	m.EXPECT().Auth().Return(configure.Auth{
		Enabled:   true,
		Downscope: "setuid",
	}).AnyTimes()
	m.EXPECT().General().Return(configure.General{
		DataDir: "/ci",
	}).AnyTimes()

	return m
}

func buildCurUserCfg(ctrl *gomock.Controller) *mock_configure.MockConfigurer {
	m := mock_configure.NewMockConfigurer(ctrl)
	m.EXPECT().Auth().Return(configure.Auth{
		Enabled: false,
	}).AnyTimes()
	m.EXPECT().General().Return(configure.General{
		DataDir: "/dir",
	}).AnyTimes()

	return m
}

func buildMissDirCfg(ctrl *gomock.Controller) *mock_configure.MockConfigurer {
	m := mock_configure.NewMockConfigurer(ctrl)
	m.EXPECT().Auth().Return(configure.Auth{
		Enabled: false,
	}).AnyTimes()
	m.EXPECT().General().Return(configure.General{}).AnyTimes()

	return m
}

func TestNewAuthorizedUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	usr, err := user.Current()
	assert.NoError(t, err, "error during pre-test configuration")

	tests := map[string]processTests{
		"invalid user provided to process from state": {
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					Username: "something_random_123",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"valid current user provided, processed from state": {
			env: envparser.ExecutorEnv{
				// Not we trust that the envparser will enforce required
				// stateful variables, thus we don't bother to verify they exist.
				StatefulEnv: envparser.StatefulEnv{
					Username: usr.Username,
					BaseDir:  "/base/dir",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertAuthorized: func(t *testing.T, auth Authorized) {
				assert.Equal(t, usr.Username, auth.Username())
				assert.Equal(t, "/base/dir", auth.BaseDir())
				assert.Equal(t, "", auth.ScriptDir())
			},
		},
		"invalid process flow from config, missing data_dir": {
			env: envparser.ExecutorEnv{},
			cfg: buildMissDirCfg(ctrl),
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unable to identify target directories: undefined 'data_dir' unsupported, please updated your configuration")
			},
		},
		"valid process flow with no authorization enabled, target current user": {
			env: envparser.ExecutorEnv{},
			cfg: buildCurUserCfg(ctrl),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := NewAuthorizedUser(tt.cfg, tt.env)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertAuthorized != nil {
				tt.assertAuthorized(t, got)
			}
		})
	}
}

func init() {
	testRedEnv = envparser.RequiredEnv{
		ConcurrentID: "0",
		ProjectSlug:  "group/project",
		UserLogin:    "tester",
		JobID:        "123",
		RunnerShort:  "short",
	}
	currentUsr, _ = user.Current()
}
