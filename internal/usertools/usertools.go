// Package usertools is a generic catch-all package for Jacamar CI that is meant to support
// any range of functionality requires by CI user level job interaction, across multiple other
// internal run mechanisms and executors.
package usertools

import (
	"os"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
)

const (
	// FilePermissions for any file/directory created.
	FilePermissions = 0700
	// FileUmask is the require Umask that must be used to all directory creation.
	FileUmask = 077
)

// PreCleanupVerification is targeted to support ensuring the minimum possible user
// directories and CI environment is available before any executor/configuration
// specific cleanup actions can be taken.
func PreCleanupVerification(au authuser.Authorized) error {
	usrCtx := au.CIUser()
	directories := []string{
		usrCtx.BaseDir,
		usrCtx.BuildsDir,
		usrCtx.CacheDir,
		usrCtx.ScriptDir,
	}

	for _, d := range directories {
		if err := verifyBasePermissions(d); err != nil {
			return err
		}

		// The verifyBasePermissions() will return a nil if a directory doesn't
		// exist. In our case we will want to generate an error.
		_, err := os.Stat(d)
		if err != nil && os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// CreateScript generates a script with the specified content and 700 permissions.
func CreateScript(filepath, contents string) error {
	return generateFile(filepath, contents, FilePermissions)
}

// CreateFile generates a file with the specified content and 600 permissions.
func CreateFile(filepath, contents string) error {
	return generateFile(filepath, contents, 0600)
}

func generateFile(filepath, contents string, perm os.FileMode) error {
	file, err := os.OpenFile(filepath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return err
	}

	_, err = file.WriteString(contents)
	if err != nil {
		_ = file.Close()
		return err
	}

	// OpenFile observes umask, we should attempt to modify just in case.
	_ = os.Chmod(filepath, perm)

	return file.Close()
}
