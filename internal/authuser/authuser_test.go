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
		UserWhitelist:  []string{"u1", "u4", "u8"},
		UserBlacklist:  []string{"u3", "u4", "u8"},
		GroupWhitelist: []string{"g2", "g5", "g8"},
		GroupBlacklist: []string{"g7", "g8"},
	}).AnyTimes()
	m.EXPECT().General().Return(configure.General{
		DataDir: "/ci",
	}).AnyTimes()

	return m
}

func buildMockMinCfg(ctrl *gomock.Controller) *mock_configure.MockConfigurer {
	m := mock_configure.NewMockConfigurer(ctrl)

	m.EXPECT().Auth().Return(configure.Auth{
		Enabled:      true,
		RunMechanism: "setuid",
	}).AnyTimes()
	m.EXPECT().General().Return(configure.General{
		DataDir: "/ci",
	}).AnyTimes()

	return m
}

func init() {
	testRedEnv = envparser.RequiredEnv{
		ConcurrentID:     "0",
		ProjectSlug:      "group/project",
		RunnerShortToken: "abc42",
		UserLogin:        "tester",
		JobID:            "123",
	}
	currentUsr, _ = user.Current()
}
