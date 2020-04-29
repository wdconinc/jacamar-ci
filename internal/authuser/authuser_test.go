package authuser

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.com/ecp-ci/hpc-executor/internal/configure"
	"gitlab.com/ecp-ci/hpc-executor/internal/envparser"
)

// checkError checks and reports error in test file.
func checkError(t *testing.T, e error) {
	if e != nil {
		t.Errorf("test infrastructure error encountered: %w", e)
	}
}

var testRedEnv envparser.RequiredEnv
var homeDirValid, dataDirValid, undefinedDirInvalid configure.Auth

func Test_Authorized_Interface(t *testing.T) {
	v := ValidUser{
		username:  "username",
		homeDir:   "homeDir",
		uid:       "1000",
		gid:       "1000",
		baseDir:   "baseDir",
		buildsDir: "buildsDir",
		cacheDir:  "cacheDir",
		scriptDir: "scriptDir",
	}

	assert.Equal(t, "username", v.Username(), "Username()")
	assert.Equal(t, "homeDir", v.HomeDir(), "HomeDir()")
	assert.Equal(t, "baseDir", v.BaseDir(), "BaseDir()")
	assert.Equal(t, "buildsDir", v.BuildsDir(), "BuildsDir()")
	assert.Equal(t, "cacheDir", v.CacheDir(), "CacheDir()")
	assert.Equal(t, "scriptDir", v.ScriptDir(), "ScriptDir()")
	assert.Equal(t, envparser.StatefulEnv{"username", "", "", "baseDir", "buildsDir", "cacheDir", "scriptDir"}, v.BuildState(), "BuildState()")
	assert.Equal(t, "Running as username UID: 1000 GID: 1000\n", v.PrepareNotification(), "PrepareNotification()")
}

func init() {
	homeDirValid = configure.Auth{
		Enabled:        true,
		DataDir:        "$HOME",
		UserWhitelist:  []string{"u1", "u4"},
		UserBlacklist:  []string{"u3", "u4"},
		GroupWhitelist: []string{"u2", "u5"},
		GroupBlacklist: []string{"u7"},
	}

	dataDirValid = configure.Auth{
		Enabled: true,
		DataDir: "/ecp",
	}

	undefinedDirInvalid = configure.Auth{
		Enabled: true,
		DataDir: "",
	}

	testRedEnv = envparser.RequiredEnv{
		ConcurrentID:     "0",
		ProjectSlug:      "group/project",
		RunnerShortToken: "abc42",
		UserLogin:        "tester",
		JobID:            "123",
	}
}
