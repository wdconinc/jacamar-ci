package authuser

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/gitlabjwt"
)

// IdentifyDirectories updates the appropriate directories in the UserContext (Basedir,
// BuildsDir, CacheDir), returning an error if encountered in the process. A fully
// validated user's context is required before invoking this method. No directories
// are created as part of this process and variables (with the exclusion of $HOME)
// will not be resolved.
func (u *UserContext) identifyDirectories(cfg configure.Configurer, req envparser.RequiredEnv) error {
	if u.homeDir == "" || u.username == "" {
		return fmt.Errorf(
			"incomplete user context detected, aborting build directory identification",
		)
	}

	gen := cfg.General()
	if gen.DataDir == "$HOME" {
		u.baseDir = u.homeDir + "/.jacamar-ci"
	} else if gen.DataDir != "" {
		if strings.Contains(gen.DataDir, "$") && cfg.Auth().RootDirCreation {
			return errors.New("unsupported configuration, root_dir_creation cannot be used with variable builds")
		}

		u.baseDir = strings.TrimSpace(gen.DataDir) + "/" + u.username
	} else {
		// Missing upstream context for the defined (config.toml) build/cache directory.
		return fmt.Errorf(
			"undefined 'data_dir' unsupported, please updated your configuration",
		)
	}

	u.buildsDir = buildDir(u.baseDir, req)
	u.cacheDir = cacheDir(u.baseDir)
	u.scriptDir = scriptDir(u.baseDir, req, u.jwt)

	if gen.CustomBuildDir {
		// Root directory creation + custom directory not supported.
		if cfg.Auth().RootDirCreation {
			return errors.New("unsupported configuration, root_dir_creation cannot be used with custom builds")
		}
		u.customBuildsDir(req)
	}

	return nil
}

// buildDir returns target for CI job's DefaultBuildDir:
// <base_dir>/builds/<runner-short>/<concurrent-id>.
func buildDir(base string, req envparser.RequiredEnv) string {
	return strings.Join([]string{base,
		"/builds/", req.RunnerShort,
		"/", zeroPadConcurrent(req),
	}, "")
}

// cacheDir returns target for CI job's DefaultCacheDir:
// <base_dir>/cache.
func cacheDir(base string) string {
	return strings.Join([]string{base, "/cache"}, "")
}

// scriptDir returns target for CI job's DefaultCacheDir:
// <base_dir>/scripts/<project-path>/<CI_JOB_ID>.
func scriptDir(base string, req envparser.RequiredEnv, jwtClaims gitlabjwt.Claims) string {
	return strings.Join([]string{base,
		"/scripts/", req.RunnerShort,
		"/", zeroPadConcurrent(req),
		"/", jwtClaims.ProjectPath,
		"/", req.JobID,
	}, "")
}

// customBuildsDir updates the buildsDir if appropriate environmental variable identified.
func (u *UserContext) customBuildsDir(req envparser.RequiredEnv) {
	dir, ok := os.LookupEnv(envparser.UserEnvPrefix + "CUSTOM_CI_BUILDS_DIR")
	if !ok {
		return
	}
	base := filepath.Clean(strings.TrimSpace(dir))
	u.buildsDir = buildDir(strings.Join([]string{base, "/", u.username}, ""), req)
}

func zeroPadConcurrent(req envparser.RequiredEnv) string {
	cID := req.ConcurrentID
	for len(cID) < 3 {
		cID = "0" + cID
	}
	return cID
}
