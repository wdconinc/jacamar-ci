// Package authuser (authorize user) maintins the complete authorization flow, leveraing the job's
// configuration as well as context provided by the custom exector to ensure a ValidUser is
// defined for the subsequent job.
package authuser

import (
	"fmt"
	"os/user"
	"strconv"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

// Authorized implements an interface allowing read-only access to a user's details.
// Once established in the authorization flow process the information is to remain
// consistant throughout the life of the job.
type Authorized interface {
	Username() string
	HomeDir() string
	IntegerID() (uid int, gid int, err error)
	BaseDir() string
	BuildsDir() string
	CacheDir() string
	ScriptDir() string
	BuildState() envparser.StatefulEnv
	PrepareNotification() string
}

// ValidUser contains authorized user details for the current CI job
type ValidUser struct {
	username    string // Local target validated username.
	homeDir     string // Local job user's home directory.
	uid         string // Local user identifier.
	gid         string // Local group identifier.
	requestUser string // Validated user(name) who is requesting access to a RunAs user.
	sharedGroup string // Shared group between requesting and validated user.
	baseDir     string // Base directory for CI job and command interactions.
	buildsDir   string // Working directory where the job will be created.
	cacheDir    string // Directory where local cache will be stored.
	scriptDir   string // Location for script generation and command execution.
}

// Username is the validated local name.
func (v ValidUser) Username() string {
	return v.username
}

// HomeDir for the validate user.
func (v ValidUser) HomeDir() string {
	return v.homeDir
}

// IntegerID returns the valid user's UID, GID as integer values.
func (v ValidUser) IntegerID() (uid int, gid int, err error) {
	uid, err = strconv.Atoi(v.uid)
	if err != nil {
		return -1, -1, fmt.Errorf(fmt.Sprintf("unable to convert valid user's UID (%s)", v.uid))
	}
	gid, err = strconv.Atoi(v.gid)
	if err != nil {
		return -1, -1, fmt.Errorf(fmt.Sprintf("unable to convert valid user's GID (%s)", v.gid))
	}
	return
}

// BaseDir directory for CI job and command interactions.
func (v ValidUser) BaseDir() string {
	return v.baseDir
}

// BuildsDir is the working directory where the job will be created.
func (v ValidUser) BuildsDir() string {
	return v.buildsDir
}

// CacheDir is the directory where local cache will be stored.
func (v ValidUser) CacheDir() string {
	return v.cacheDir
}

// ScriptDir is the directory for script storage and command execution.
func (v ValidUser) ScriptDir() string {
	return v.scriptDir
}

// BuildState populates and return the StatefulEnv.
func (v ValidUser) BuildState() envparser.StatefulEnv {
	return envparser.StatefulEnv{
		Username:  v.username,
		BaseDir:   v.baseDir,
		BuildsDir: v.buildsDir,
		CacheDir:  v.cacheDir,
		ScriptDir: v.scriptDir,
	}
}

// PrepareNotification returns details on the current job's validated user to
// used
func (v ValidUser) PrepareNotification() string {
	return fmt.Sprintf("Running as %s UID: %s GID: %s\n", v.username, v.uid, v.gid)
}

// NewValidUser processes and identifies a fully validated user for the subsequent CI job. The
// executors current environments and configured authorization options are used to dictate
func NewValidUser(auth configure.Auth, env envparser.ExecutorEnv, general configure.General) (valid ValidUser, err error) {
	// The StatefulEnv mechanisms are atomic, all required fields must be present if it was used.
	if env.StatefulEnv.Username != "" {
		return processFromState(env.StatefulEnv)
	}
	return processFlow(auth, env, general)
}

func CurrentUser() (*user.User, error) {
	return user.Current()
}
