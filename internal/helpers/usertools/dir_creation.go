/*
	Add LICENSE details
*/

package usertools

import (
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"gitlab.com/ecp-ci/hpc-executor/internal/authuser"
)

// CreateDirectories manages the CI directory creation process for a validated user
// and target directory structures.
func CreateDirectories(valid authuser.ValidUser) error {
	if err := verifyBasePermissions(valid.BaseDir); err != nil {
		return err
	}

	if err := verifyBaseUsed(valid); err != nil {
		return err
	}

	return mkdir([]string{valid.BaseDir, valid.BuildsDir, valid.CacheDir, valid.ScriptDir})
}

// verifyBaseUsed checks all appropriate directtories to ensure that they are
// found within the secured base directory.
func verifyBaseUsed(valid authuser.ValidUser) error {
	errMsg := "target %s directory not located within the secure folder (%s)"

	if !strings.HasPrefix(valid.BuildsDir, valid.BaseDir) {
		return fmt.Errorf(errMsg, "build", valid.BuildsDir)
	}

	if !strings.HasPrefix(valid.ScriptDir, valid.BaseDir) {
		return fmt.Errorf(errMsg, "script", valid.ScriptDir)
	}

	// In the future we may need to support a remote caching directory/mechanism?
	if !strings.HasPrefix(valid.CacheDir, valid.BaseDir) {
		return fmt.Errorf(errMsg, "cache", valid.CacheDir)
	}

	return nil
}

// mkdir creates every directory provided with the package's defined dirPermissions.
func mkdir(dirs []string) error {
	for _, d := range dirs {
		path := filepath.Clean(d)
		if err := os.MkdirAll(path, dirPermissions); err != nil {
			return err
		}
	}
	return nil
}

// verifyBasePermissions ensures that is an existing base directory is found, permissions
// and ownership is validated.
func verifyBasePermissions(path string) error {
	if path == "" {
		return errors.New("no base directory defined, verify runner configuration")
	}

	info, err := os.Stat(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	} else if os.IsNotExist(err) {
		return nil
	}

	usr, err := user.Current()
	if err != nil {
		return fmt.Errorf("error while attempting to identifying current user: %w", err)
	}

	uid, _ := strconv.Atoi(usr.Uid)
	if info.Sys().(*syscall.Stat_t).Uid != uint32(uid) {
		return fmt.Errorf("invalid ownership detected on directory %s, this must be manually addressed before jobs can continue", path)
	}

	if info.Mode().String() != "drwx------" {
		return fmt.Errorf("invalid permissions detected on directory %s (%s), this must be manually addressed before jobs can continue", path, info.Mode().String())
	}

	return nil
}
