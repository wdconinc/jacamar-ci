package overrides

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
)

func Test_askpass_JobCleanup(t *testing.T) {
	t.Run("file removed, GIT_TRACE", func(t *testing.T) {
		t.Setenv("CUSTOM_ENV_GIT_TRACE", "1")

		dir := t.TempDir()
		a := askpass{
			jobToken:  "abc123",
			scriptDir: dir,
			msg:       logging.NewMessenger(),
		}

		a.create()
		a.JobCleanup()
	})

	t.Run("no builds directory defined (lacking state)", func(t *testing.T) {
		// Nothing should occur...
		askpass{}.JobCleanup()
	})
}

func Test_defaults_createAskpass(t *testing.T) {
	t.Run("ensure default credentials folder returned", func(t *testing.T) {
		dir := t.TempDir()
		a := askpass{
			jobToken:  "abc123",
			scriptDir: dir,
			msg:       logging.NewMessenger(),
		}
		t.Setenv(envkeys.UserEnvPrefix+envkeys.GitTrace, "1")

		a.create()
		assert.FileExists(t, a.filename())
	})
}
