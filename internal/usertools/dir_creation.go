package usertools

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"syscall"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
)

// CreateDirectories manages the CI directory creation process for a validated user
// and target directory structures.
func CreateDirectories(au authuser.Authorized) error {
	if err := verifyBasePermissions(au.BaseDir()); err != nil {
		return err
	}

	return mkdir([]string{au.BaseDir(), au.BuildsDir(), au.CacheDir(), au.ScriptDir()})
}

// mkdir creates every directory provided with the package's defined dirPermissions.
func mkdir(dirs []string) error {
	syscall.Umask(077) // Enforce 0700 directory creation for user.

	for _, d := range dirs {
		path := filepath.Clean(d)
		if err := os.MkdirAll(path, FilePermissions); err != nil {
			return err
		}
	}
	return nil
}

var curUserFactory = authuser.CurrentUser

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

	usr, err := curUserFactory()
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
