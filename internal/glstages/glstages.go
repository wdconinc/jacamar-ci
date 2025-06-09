// Package glstages organizes a variety of simple checks that can be used to
// tie specific actions/behaviors to stages found in the custom executor.
package glstages

import "strings"

type Stage string

const (
	ConfigExec  Stage = "config_exec"
	PrepareExec Stage = "prepare_exec"
	CleanupExec Stage = "cleanup_exec"

	PrepareScript            Stage = "prepare_script"
	GetSources               Stage = "get_sources"
	RestoreCache             Stage = "restore_cache"
	DownloadArtifacts        Stage = "download_artifacts"
	StepScript               Stage = "step_script"
	BuildScript              Stage = "build_script"
	AfterScript              Stage = "after_script"
	ArchiveCache             Stage = "archive_cache"
	ArchiveCacheOnFailure    Stage = "archive_cache_on_failure"
	UploadArtifactsOnSuccess Stage = "upload_artifacts_on_success"
	UploadArtifactsOnFailure Stage = "upload_artifacts_on_failure"
	CleanupFileVariables     Stage = "cleanup_file_variables"

	stepPrefix = "step_"
)

var (
	artifactStages = map[Stage]bool{
		DownloadArtifacts:        true,
		UploadArtifactsOnSuccess: true,
		UploadArtifactsOnFailure: true,
	}
	cleanupStages = map[Stage]bool{
		ArchiveCache:             true,
		ArchiveCacheOnFailure:    true,
		UploadArtifactsOnFailure: true,
		UploadArtifactsOnSuccess: true,
		CleanupFileVariables:     true,
		CleanupExec:              true,
	}
	userRunStages = map[Stage]bool{
		BuildScript: true,
		AfterScript: true,
		StepScript:  true,
	}
)

// PrepareExecStage identifies if the stage is associated with prepare_exec.
func (s Stage) PrepareExecStage() bool {
	return s == PrepareExec
}

// ConfigExecStage identifies if the stage is associated with config_exec.
func (s Stage) ConfigExecStage() bool {
	return s == ConfigExec
}

// CleanupExecStage identifies if the stage is associated with cleanup_exec.
func (s Stage) CleanupExecStage() bool {
	return s == CleanupExec
}

func (s Stage) PrepareScriptStage() bool {
	return s == PrepareScript
}

func (s Stage) GetSourcesStage() bool {
	return s == GetSources
}

// UserRunStage identifies stages where a user defined image would be appropriate.
func (s Stage) UserRunStage() bool {
	return userRunStages[s] || s.hasPrefix(stepPrefix)
}

// StepScriptStage identifies if the provides stage is the 'step_script' (e.g.,
// combination before_script + script).
func (s Stage) StepScriptStage() bool {
	return s == StepScript || s == BuildScript
}

// PotentialGitStage identifies if the stage has the potential for Git command.
func (s Stage) PotentialGitStage() bool {
	return s.GetSourcesStage() || s.UserRunStage()
}

func (s Stage) ArtifactsStage() bool {
	return artifactStages[s]
}

// JobCleanupStage identifies if the stage is associated with anything caching,
// artifact uploading, and cleanup actions within a job that are managed by
// a runner generate script.
func (s Stage) JobCleanupStage() bool {
	return cleanupStages[s]
}

//

func (s Stage) hasPrefix(prefix string) bool {
	return strings.HasPrefix(string(s), prefix)
}
