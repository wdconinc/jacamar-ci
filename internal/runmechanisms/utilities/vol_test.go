package utilities

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_logging"
)

const (
	bindOpt = "--bind"
)

func Test_UserDefVolumes(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	msg := mock_logging.NewMockMessenger(ctrl)
	msg.EXPECT().Warn(gomock.Any()).Times(1)

	t.Run("invalid user key", func(t *testing.T) {
		t.Setenv(envkeys.UserEnvPrefix+"RUN_MECH_INVALID_0", "${PATH}")
		t.Setenv(envkeys.UserEnvPrefix+"RUN_MECH_INVALID_1", "/src")

		assert.Equal(t, "'--bind=/src'", UserDefVolumes("RUN_MECH_INVALID", bindOpt, msg))
	})

	t.Run("valid user keys", func(t *testing.T) {
		t.Setenv(envkeys.UserEnvPrefix+"RUN_MECH_VALID_0", "/mnt:/mnt")
		t.Setenv(envkeys.UserEnvPrefix+"RUN_MECH_VALID_1", "/src")

		assert.Equal(t, "'--bind=/mnt:/mnt' '--bind=/src'", UserDefVolumes("RUN_MECH_VALID", bindOpt, msg))
	})

	t.Run("key not found", func(t *testing.T) {
		assert.Empty(t, UserDefVolumes("RUN_MECH_NOT_FOUND", bindOpt, msg))
	})
}

func Test_Mounts(t *testing.T) {
	env := envparser.ExecutorEnv{
		StatefulEnv: envparser.StatefulEnv{
			BuildsDir:   "/builds",
			CacheDir:    "/cache",
			ScriptDir:   "/scripts",
			ProjectPath: "proj",
		},
	}
	t.Run("builds", func(t *testing.T) {
		assert.Equal(t, "'--bind=/builds'", BuildsMount(bindOpt, false, env))
		assert.Contains(t, BuildsMount(bindOpt, true, env), "/builds:/builds")
	})

	t.Run("scripts", func(t *testing.T) {
		assert.Equal(t, "'--bind=/scripts'", ScriptMount(bindOpt, false, env))
		assert.Contains(t, ScriptMount(bindOpt, true, env), "/scripts:/scripts")
	})

	t.Run("cache", func(t *testing.T) {
		assert.Equal(t, "'--bind=/cache/proj'", CacheMount(bindOpt, false, env))
		assert.Contains(t, CacheMount(bindOpt, true, env), "/cache/proj:/cache/proj")
	})
}
