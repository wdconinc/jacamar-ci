package authuser

import (
	"fmt"

	"gitlab.com/ecp-ci/hpc-executor/internal/configure"
	"gitlab.com/ecp-ci/hpc-executor/internal/envparser"
)

// IdentifyDirectories updates the appropriate directories in the AbbstractConfig (Basedir, BuildsDir, CacheDir),
// returning an error if encountered in the process. No directories are created as part of this process.
func (v *ValidUser) identifyDirectories(auth configure.Auth, req envparser.RequiredEnv) error {
	if v.homeDir == "" || v.username == "" {
		return fmt.Errorf("incomplete user identification detected, aborting build directory creation")
	}

	if auth.DataDir == "$HOME" {
		v.prepHomeDataDir(req)
		return nil
	} else if auth.DataDir != "" {
		v.prepDefinedDataDir(auth, req)
		return nil
	}

	// TODO (paulbry) missing upstream context for the defined (config.toml) build/cache directory
	return fmt.Errorf("undefined authorization 'data_dir' in job configuration unsupported at this time")
}

func (v *ValidUser) prepHomeDataDir(req envparser.RequiredEnv) {
	v.baseDir = v.homeDir + "/.hpc-executor"
	v.buildsDir = buildDir(v.baseDir)
	v.cacheDir = cacheDir(v.baseDir, req)
	v.scriptDir = scriptDir(v.baseDir, req)
}

func (v *ValidUser) prepDefinedDataDir(auth configure.Auth, req envparser.RequiredEnv) {
	v.baseDir = auth.DataDir + "/" + v.username
	v.buildsDir = buildDir(v.baseDir)
	v.cacheDir = cacheDir(v.baseDir, req)
	v.scriptDir = scriptDir(v.baseDir, req)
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
