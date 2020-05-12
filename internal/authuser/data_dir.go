package authuser

import (
	"fmt"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

// IdentifyDirectories updates the appropriate directories in the AbbstractConfig (Basedir, BuildsDir, CacheDir),
// returning an error if encountered in the process. No directories are created as part of this process.
func (v *ValidUser) identifyDirectories(dataDir string, req envparser.RequiredEnv) error {
	if v.homeDir == "" || v.username == "" {
		return fmt.Errorf("incomplete user identification detected, aborting build directory creation")
	}

	if dataDir == "$HOME" {
		v.prepHomeDataDir(req)
		return nil
	} else if dataDir != "" {
		v.prepDefinedDataDir(dataDir, req)
		return nil
	}

	// Missing upstream context for the defined (config.toml) build/cache directory.
	return fmt.Errorf("undefined authorization 'data_dir' in job configuration unsupported")
}

func (v *ValidUser) prepHomeDataDir(req envparser.RequiredEnv) {
	v.baseDir = v.homeDir + "/.jacamar-ci"
	v.buildsDir = buildDir(v.baseDir)
	v.cacheDir = cacheDir(v.baseDir, req)
	v.scriptDir = scriptDir(v.baseDir, req)
}

func (v *ValidUser) prepDefinedDataDir(dataDir string, req envparser.RequiredEnv) {
	v.baseDir = dataDir + "/" + v.username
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
