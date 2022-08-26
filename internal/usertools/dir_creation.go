package usertools

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"syscall"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

type dirInfo struct {
	path     string
	notFound bool
	info     os.FileInfo
}

// CreateDirectories manages the CI directory creation process for a validated user
// and target directory structures. This should only be initiated after the user
// authorization process has been completed successfully and all user context can be
// trusted. The creation process will enforce strict directory permission and ownership
// criteria on all directories (base, builds cache, and script) against the current user.
func CreateDirectories(state envparser.StatefulEnv, opt configure.General) error {
	directories := []string{
		state.BaseDir,
		state.BuildsDir,
		state.CacheDir,
		state.ScriptDir,
	}

	for _, path := range directories {
		dir, err := identifyDirectory(path)
		if err != nil {
			return err
		}

		basePermissions := OwnerPermissions
		if checkGroupPermissions(opt) {
			basePermissions = GroupPermissions
		}

		// It is worth verifying the permissions for each and every directory
		// to account for potential
		if err = dir.verifyBasePermissions(); err != nil {
			return err
		}
		if err = dir.mkdir(basePermissions); err != nil {
			return err
		}
	}

	return nil
}

func identifyDirectory(path string) (dirInfo, error) {
	if path == "" {
		return dirInfo{}, errors.New("no base directory defined, verify runner configuration")
	}

	resolvedPath, err := filepath.EvalSymlinks(path)
	if err != nil && !os.IsNotExist(err) {
		return dirInfo{}, fmt.Errorf("failed to resolve target directory: %w", err)
	}

	dir := dirInfo{}
	if resolvedPath != "" {
		dir.path = resolvedPath
	} else {
		dir.path = path
	}

	info, err := os.Stat(dir.path)
	if err != nil && !os.IsNotExist(err) {
		return dir, fmt.Errorf("failed to identify target directory: %w", err)
	} else if os.IsNotExist(err) {
		dir.notFound = true
	}
	dir.info = info

	return dir, nil
}

var curUserFactory = authuser.CurrentUser

// verifyBasePermissions ensures that if an existing directory is found, permissions
// and ownership are validated against the current user.
func (d dirInfo) verifyBasePermissions() error {
	if d.notFound || d.info == nil {
		// If the directory is not found we have nothing to verify.
		return nil
	}

	usr, err := curUserFactory()
	if err != nil {
		return fmt.Errorf("error while attempting to identifying current user: %w", err)
	}

	uid, _ := strconv.Atoi(usr.Uid)
	if d.info.Sys().(*syscall.Stat_t).Uid != uint32(uid) {
		return fmt.Errorf(
			"invalid ownership detected on directory %s, this must be manually addressed",
			d.path,
		)
	}

	// check that this is definitely a directory
	if !d.info.IsDir() {
		return fmt.Errorf(
			"%s is not a directory, this must be manually addressed",
			d.path,
		)
	}

	// check the lower 6 bits and fail if any are set
	// the lower 6 bits represent group/world permissions (see https://pkg.go.dev/io/fs#FileMode)
	if d.info.Mode()&0077 != 0 {
		return fmt.Errorf(
			"invalid permissions for directory %s (currently %s, need to be 700), this must be manually addressed",
			d.path,
			d.info.Mode().String(),
		)
	}

	return nil
}

func checkGroupPermissions(opt configure.General) bool {
	return opt.GroupPermissions && opt.FFGroupPermissions
}

// mkdir creates every directory provided with the package's defined dirPermissions.
func (d dirInfo) mkdir(permissions int) error {
	if err := os.MkdirAll(d.path, os.FileMode(permissions)); err != nil {
		return err
	}

	// Enforce 0700 directory creation for user in case there are conflicts
	// with umask or other system defaults.
	return os.Chmod(d.path, os.FileMode(permissions))
}
