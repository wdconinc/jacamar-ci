package glstages

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_Stages(t *testing.T) {
	t.Run("UserRuneStage step_*", func(t *testing.T) {
		assert.True(t, UserRunStage("step_example"))
	})

	t.Run("StepScriptStage step_*", func(t *testing.T) {
		assert.False(t, StepScriptStage("step_example"))
	})

	t.Run("artifacts", func(t *testing.T) {
		assert.True(t, ArtifactsStage(UploadArtifactsOnSuccessStr))
	})

	t.Run("get_sources", func(t *testing.T) {
		assert.True(t, PotentialGitStage(GetSourcesStr))
	})

	t.Run("prepare_script", func(t *testing.T) {
		assert.True(t, PrepareScriptStage(PrepareScriptStr))
	})

	t.Run("file cleanup", func(t *testing.T) {
		assert.True(t, JobCleanupStage(CleanupFileVariablesStr))
	})

	t.Run("*_exec stages", func(t *testing.T) {
		assert.True(t, PrepareExecStage(PrepareExecStr))
		assert.True(t, CleanupExecStage(CleanupExecStr))
	})
}
