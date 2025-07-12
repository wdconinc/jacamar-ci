package overrides

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
)

func Test_regexp(t *testing.T) {
	expressions := []string{
		artifactsExp,
		credentialExp,
		gitURLExp,
		rmConfigExp,
	}

	for _, v := range expressions {
		_, err := regexp.Compile(v)
		assert.NoError(t, err)
	}
}

func Test_Initialize(t *testing.T) {
	env := envparser.ExecutorEnv{
		StatefulEnv: envparser.StatefulEnv{
			BuildsDir:   t.TempDir(),
			ProjectPath: "group/project",
			ScriptDir:   t.TempDir(),
		},
		RequiredEnv: envparser.RequiredEnv{
			JobToken: "abc123",
		},
	}

	t.Run("unrestricted command line", func(t *testing.T) {
		got := Initialize(glstages.GetSources, env, configure.General{UnrestrictedCmdline: true})

		assert.Len(t, got.ScriptPreAppend(), 0)
		assert.Equal(t, "hello", got.ModifyEval("hello"))
		got.PreRunExec()
		got.JobCleanup()
	})

	t.Run("defaults - get_sources", func(t *testing.T) {
		t.Setenv(envkeys.UserEnvPrefix+envkeys.TempProjectDir, t.TempDir())
		t.Setenv(envkeys.UserEnvPrefix+envkeys.CIProjectDir, t.TempDir())

		got := Initialize(glstages.GetSources, env, configure.General{})

		assert.GreaterOrEqual(t, len(got.ScriptPreAppend()), 4)
		assert.Equal(t, "rm -f /example/.git/config-override", got.ModifyEval("rm -f /example/.git/config"))
		got.PreRunExec()
		got.JobCleanup()
	})

	t.Run("defaults - artifacts", func(t *testing.T) {
		got := Initialize(glstages.UploadArtifactsOnFailure, env, configure.General{})

		assert.Len(t, got.ScriptPreAppend(), 0)
		assert.Equal(t, "rm -f /example/.git/config", got.ModifyEval("rm -f /example/.git/config"))
		assert.Equal(t, "gitlab-runner artifacts-uploader", got.ModifyEval("gitlab-runner artifacts-uploader --token abc123"))
		got.PreRunExec()
		got.JobCleanup()
	})

	t.Run("defaults - step", func(t *testing.T) {
		got := Initialize(glstages.StepScript, env, configure.General{})

		assert.GreaterOrEqual(t, len(got.ScriptPreAppend()), 1)
		assert.Equal(t, "rm -f /example/.git/config", got.ModifyEval("rm -f /example/.git/config"))
		got.PreRunExec()
		got.JobCleanup()
	})

	t.Run("ff interactive - get_sources", func(t *testing.T) {
		t.Setenv(envkeys.UserEnvPrefix+envkeys.TempProjectDir, t.TempDir())
		t.Setenv(envkeys.UserEnvPrefix+envkeys.CIProjectDir, t.TempDir())

		got := Initialize(glstages.GetSources, env, configure.General{FFGitInteractive: true})

		assert.Equal(
			t,
			"git config -f /example credential.interactive true",
			got.ModifyEval("git config -f /example credential.interactive false"),
		)
	})
}

func Test_containsAction(t *testing.T) {
	t.Run("working example", func(t *testing.T) {
		eval := []string{
			"Hello",
			"example",
		}

		got := containsAction(eval, `[hH]ello`, func(s string) string { return "World!" })

		assert.Len(t, got, 2)
		assert.Equal(t, "World!", got[0])
		assert.Equal(t, "example", got[1])
	})
}
