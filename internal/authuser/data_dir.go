package authuser

import (
	"fmt"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

// IdentifyDirectories updates the appropriate directories in the UserContext (Basedir, BuildsDir, CacheDir),
// returning an error if encountered in the process. A fully validated user's context is required before
// invoking this method. No directories are created as part of this process.
func (u *UserContext) identifyDirectories(dataDir string, req envparser.RequiredEnv) error {
	if u.homeDir == "" || u.username == "" {
		return fmt.Errorf("incomplete user context detected, aborting build directory identification")
	}

	if dataDir == "$HOME" {
		u.prepHomeDataDir(req)
		return nil
	} else if dataDir != "" {
		u.prepDefinedDataDir(dataDir, req)
		return nil
	}

	// Missing upstream context for the defined (config.toml) build/cache directory.
	return fmt.Errorf("undefined 'data_dir' unsupported, please updated your configuration")
}

func (u *UserContext) prepHomeDataDir(req envparser.RequiredEnv) {
	u.baseDir = u.homeDir + "/.jacamar-ci"
	u.buildsDir = buildDir(u.baseDir)
	u.cacheDir = cacheDir(u.baseDir, req)
	u.scriptDir = scriptDir(u.baseDir, req)
}

func (u *UserContext) prepDefinedDataDir(dataDir string, req envparser.RequiredEnv) {
	u.baseDir = dataDir + "/" + u.username
	u.buildsDir = buildDir(u.baseDir)
	u.cacheDir = cacheDir(u.baseDir, req)
	u.scriptDir = scriptDir(u.baseDir, req)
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
