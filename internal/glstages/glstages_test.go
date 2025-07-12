package glstages

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_Stages(t *testing.T) {
	t.Run("UserRuneStage step_*", func(t *testing.T) {
		assert.True(t, Stage("step_example").UserRunStage())
	})

	t.Run("StepScriptStage step_*", func(t *testing.T) {
		assert.False(t, Stage("step_example").StepScriptStage())
	})

	t.Run("artifacts", func(t *testing.T) {
		assert.True(t, UploadArtifactsOnSuccess.ArtifactsStage())
	})

	t.Run("get_sources", func(t *testing.T) {
		assert.True(t, GetSources.PotentialGitStage())
	})

	t.Run("prepare_script", func(t *testing.T) {
		assert.True(t, PrepareScript.PrepareScriptStage())
	})

	t.Run("file cleanup", func(t *testing.T) {
		assert.True(t, CleanupFileVariables.JobCleanupStage())
	})

	t.Run("*_exec stages", func(t *testing.T) {
		assert.True(t, PrepareExec.PrepareExecStage())
		assert.True(t, ConfigExec.ConfigExecStage())
		assert.True(t, CleanupExec.CleanupExecStage())
	})
}
