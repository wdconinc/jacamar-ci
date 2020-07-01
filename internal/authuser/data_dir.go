package authuser

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

// IdentifyDirectories updates the appropriate directories in the UserContext (Basedir, BuildsDir, CacheDir),
// returning an error if encountered in the process. A fully validated user's context is required before
// invoking this method. No directories are created as part of this process.
func (u *UserContext) identifyDirectories(gen configure.General, req envparser.RequiredEnv) error {
	if u.homeDir == "" || u.username == "" {
		return fmt.Errorf("incomplete user context detected, aborting build directory identification")
	}

	if gen.DataDir == "$HOME" {
		u.prepHomeDataDir(gen, req)
		return nil
	} else if gen.DataDir != "" {
		u.prepDefinedDataDir(gen, req)
		return nil
	}

	// Missing upstream context for the defined (config.toml) build/cache directory.
	return fmt.Errorf("undefined 'data_dir' unsupported, please updated your configuration")
}

func (u *UserContext) prepHomeDataDir(gen configure.General, req envparser.RequiredEnv) {
	u.baseDir = u.homeDir + "/.jacamar-ci"
	u.buildsDir = buildDir(u.baseDir)
	u.cacheDir = cacheDir(u.baseDir, gen.SharedCacheDir, req)
	u.scriptDir = scriptDir(u.baseDir, req)

	if gen.CustomBuildDir {
		base := customBuildsDir(u.homeDir)
		if base != "" {
			base = strings.Join([]string{base, "/", u.username}, "")
			u.buildsDir = buildDir(base)
		}
	}
}

func (u *UserContext) prepDefinedDataDir(gen configure.General, req envparser.RequiredEnv) {
	u.baseDir = strings.TrimSpace(gen.DataDir) + "/" + u.username
	u.buildsDir = buildDir(u.baseDir)
	u.cacheDir = cacheDir(u.baseDir, gen.SharedCacheDir, req)
	u.scriptDir = scriptDir(u.baseDir, req)

	if gen.CustomBuildDir {
		base := customBuildsDir(u.homeDir)
		if base != "" {
			base = strings.Join([]string{base, "/", u.username}, "")
			u.buildsDir = buildDir(base)
		}
	}
}

// buildDir returns target for CI job's DefaultBuildDir
// <base_dir>/builds - runner script will create the rest of the path
func buildDir(base string) string {
	return strings.Join([]string{base, "/builds"}, "")
}

// cacheDir returns target for CI job's DefaultCacheDir
// <base_dir>/cache/<CI_RUNNER_SHORT_TOKEN> - runner script will create the rest of the path
func cacheDir(base string, shared bool, req envparser.RequiredEnv) (path string) {
	path = strings.Join([]string{base, "/cache"}, "")
	if !shared {
		path = strings.Join([]string{path, "/", req.RunnerShortToken}, "")
	}
	return
}

// scriptDir returns target for CI job's DefaultCacheDir
// <base_dir>/scripts/<CI_RUNNER_SHORT_TOKEN>/<CI_JOB_ID>
func scriptDir(base string, req envparser.RequiredEnv) string {
	return strings.Join([]string{base, "/scripts/", req.RunnerShortToken, "/", req.JobID}, "")
}

func customBuildsDir(home string) string {
	dir, ok := os.LookupEnv(envparser.UserEnvPrefix + "CUSTOM_CI_BUILDS_DIR")
	if !ok {
		return ""
	}

	dir = strings.Replace(dir, "$HOME", home, 1)
	return filepath.Clean(strings.TrimSpace(dir))
}
