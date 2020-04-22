package authuser

import (
	"fmt"

	"gitlab.com/ecp-ci/hpc-executor/internal/authconfig"
	"gitlab.com/ecp-ci/hpc-executor/internal/envparser"
)

// IdentifyDirectories updates the appropriate directories in the AbbstractConfig (Basedir, BuildsDir, CacheDir),
// returning an error if encountered in the process. No directories are created as part of this process.
func (v *ValidUser) identifyDirectories(auth authconfig.Auth, req envparser.RequiredEnv) error {
	if v.HomeDir == "" || v.Username == "" {
		return fmt.Errorf("incomplete user identification detected, aborting build directory creation")
	}

	if auth.DataDir == "$HOME" {
		v.prepHomeDataDir(auth, req)
		return nil
	} else if auth.DataDir != "" {
		v.prepDefinedDataDir(auth, req)
		return nil
	}

	// TODO (paulbry) missing upstream context for the defined (config.toml) build/cache directory
	return fmt.Errorf("undefined authorization 'data_dir' in job configuration unsupported at this time")
}

func (v *ValidUser) prepHomeDataDir(auth authconfig.Auth, req envparser.RequiredEnv) {
	v.BaseDir = v.HomeDir + "/.hpc-executor"
	v.BuildsDir = buildDir(v.BaseDir)
	v.CacheDir = cacheDir(v.BaseDir, req)
	v.ScriptDir = scriptDir(v.BaseDir, req)
}

func (v *ValidUser) prepDefinedDataDir(auth authconfig.Auth, req envparser.RequiredEnv) {
	v.BaseDir = auth.DataDir + "/" + v.Username
	v.BuildsDir = buildDir(v.BaseDir)
	v.CacheDir = cacheDir(v.BaseDir, req)
	v.ScriptDir = scriptDir(v.BaseDir, req)
}

// buildDir returns target for CI job's DefaultBuildDir
// <base_dir>/builds
func buildDir(base string) string {
	return fmt.Sprintf("%s/builds", base)
}

// cacheDir returns target for CI job's DefaultCacheDir
// <base_dir>/cache/<CI_RUNNER_SHORT_TOKEN>
func cacheDir(base string, req envparser.RequiredEnv) string {
	return fmt.Sprintf("%s/cache/%s", base, req.RunnerShortToken)
}

// scriptDir returns target for CI job's DefaultCacheDir
// <base_dir>/script/<CI_RUNNER_SHORT_TOKEN>/<CI_JOB_ID>
func scriptDir(base string, req envparser.RequiredEnv) string {
	return fmt.Sprintf("%s/script/%s/%s", base, req.RunnerShortToken, req.JobID)
}
