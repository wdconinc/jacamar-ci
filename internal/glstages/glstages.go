// Package glstages organizes a variety of simple checks that can be used to
// tie specific actions/behaviors to stages found in the custom executor.
package glstages

import "strings"

const (
	ConfigExecStr  = "config_exec"
	PrepareExecStr = "prepare_exec"
	CleanupExecStr = "cleanup_exec"

	PrepareScriptStr            = "prepare_script"
	GetSourcesStr               = "get_sources"
	RestoreCacheStr             = "restore_cache"
	DownloadArtifactsStr        = "download_artifacts"
	StepScriptStr               = "step_script"
	BuildScriptStr              = "build_script"
	AfterScriptStr              = "after_script"
	ArchiveCacheStr             = "archive_cache"
	ArchiveCacheOnFailureStr    = "archive_cache_on_failure"
	UploadArtifactsOnSuccessStr = "upload_artifacts_on_success"
	UploadArtifactsOnFailureStr = "upload_artifacts_on_failure"
	CleanupFileVariablesStr     = "cleanup_file_variables"

	stepPrefix = "step_"
)

// PrepareExecStage identifies if the stage is associated with prepare_exec.
func PrepareExecStage(s string) bool {
	return s == PrepareExecStr
}

// CleanupExecStage identifies if the stage is associated with cleanup_exec.
func CleanupExecStage(s string) bool {
	return s == CleanupExecStr
}

func PrepareScriptStage(s string) bool {
	return s == PrepareScriptStr
}

func GetSourcesStage(s string) bool {
	return s == GetSourcesStr
}

// UserRunStage identifies stages where a user defined image would be appropriate.
func UserRunStage(s string) bool {
	return strings.HasPrefix(s, stepPrefix) ||
		s == BuildScriptStr || s == AfterScriptStr
}

// StepScriptStage identifies if the provides stage is the 'step_script' (e.g.,
// combination before_script + script).
func StepScriptStage(s string) bool {
	return s == StepScriptStr || s == BuildScriptStr
}

// PotentialGitStage identifies if the stage has the potential for Git command.
func PotentialGitStage(s string) bool {
	return GetSourcesStage(s) || UserRunStage(s)
}

func ArtifactsStage(s string) bool {
	return strings.Contains(s, "artifacts")
}

// JobCleanupStage identifies if the stage is associated with anything caching,
// artifact uploading, and cleanup actions within a job that are managed by
// a runner generate script.
func JobCleanupStage(s string) bool {
	supported := map[string]bool{
		ArchiveCacheStr:             true,
		ArchiveCacheOnFailureStr:    true,
		UploadArtifactsOnFailureStr: true,
		UploadArtifactsOnSuccessStr: true,
		CleanupFileVariablesStr:     true,
		CleanupExecStr:              true,
	}

	return supported[s]
}
