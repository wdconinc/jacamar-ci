// Package authuser (authorize user) maintains the complete authorization flow, leveraging
// the job's configuration as well as context provided by the custom executor to ensure a
// fully authorized user is identified for the CI job.
package authuser

import (
	"fmt"
	"os/user"

	"github.com/sirupsen/logrus"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser/validation"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/gitlabjwt"
)

// Authorized implements an interface allowing read-only access to the established
// user context. All information is identified during a job's configuration stage
// and remains consistent throughout the life of the job.
type Authorized interface {
	// Username for the validated user.
	Username() string
	// HomeDir for the validate user.
	HomeDir() string
	// IntegerID returns the valid user's UID, GID as integer values.
	IntegerID() (uid int, gid int)
	// Groups returns users group ids.
	Groups() []uint32
	// BaseDir directory for CI job and command interactions.
	BaseDir() string
	// BuildsDir is the working directory created on the local file system.
	BuildsDir() string
	// CacheDir is the working directory created on the local file system.
	CacheDir() string
	// ScriptDir is the directory for script storage and command execution.
	ScriptDir() string
	// SharedBuildsDir whether the builds directory is shared between concurrent jobs.
	SharedBuildsDir() bool
	// BuildState populates and return the StatefulEnv.
	BuildState() envparser.StatefulEnv
	// PrepareNotification returns details on the current job's validated user to
	// used in the prepare message.
	PrepareNotification() string
	// GitLabAccount returns the user's target GitLab account for usage during the
	// config_exec stage only! This account name may be a service account based
	// upon any override provided through the RunAs functionality.
	GitLabAccount() string
	// JobJWT returns a subset of the claims from a validated JSON web token
	// associated with the current CI job. This is only present when authorization
	// has not been disabled.
	JobJWT() gitlabjwt.Claims
}

// UserContext contains validated user details for the current CI job.
type UserContext struct {
	username      string // Local target username.
	homeDir       string // Local job user's home directory.
	uid           string // Local user identifiers.
	iUid          int
	gid           string // Local group identifiers.
	iGid          int
	groups        []uint32 // supplementary groups ids
	baseDir       string   // Base directory for CI job and command interactions.
	buildsDir     string   // Working directory where the job will be created.
	cacheDir      string   // Directory where local cache will be stored.
	scriptDir     string   // Location for script generation and command execution.
	gitlabAccount string   // Target GitLab account for usage with service user + broker
	jwt           gitlabjwt.Claims
}

func (u UserContext) Username() string {
	return u.username
}

func (u UserContext) HomeDir() string {
	return u.homeDir
}

func (u UserContext) IntegerID() (uid int, gid int) {
	return u.iUid, u.iGid
}

func (u UserContext) Groups() []uint32 {
	return u.groups
}

func (u UserContext) BaseDir() string {
	return u.baseDir
}

func (u UserContext) BuildsDir() string {
	return u.buildsDir
}

func (u UserContext) CacheDir() string {
	return u.cacheDir
}

func (u UserContext) ScriptDir() string {
	return u.scriptDir
}

func (u UserContext) SharedBuildsDir() bool {
	return false
}

func (u UserContext) BuildState() envparser.StatefulEnv {
	return envparser.StatefulEnv{
		Username:    u.username,
		BaseDir:     u.baseDir,
		BuildsDir:   u.buildsDir,
		CacheDir:    u.cacheDir,
		ScriptDir:   u.scriptDir,
		ProjectPath: u.jwt.ProjectPath,
	}
}

func (u UserContext) PrepareNotification() string {
	return fmt.Sprintf("Running as %s UID: %s GID: %s\n", u.username, u.uid, u.gid)
}

func (u UserContext) GitLabAccount() string {
	return u.gitlabAccount
}

func (u UserContext) JobJWT() gitlabjwt.Claims {
	return u.jwt
}

type validators struct {
	runAs  validation.RunAsValidator
	jobJWT gitlabjwt.Validator
}

var estValid func(configure.Configurer, envparser.ExecutorEnv) (validators, error)

func establishValidators(cfg configure.Configurer, env envparser.ExecutorEnv) (validators, error) {
	rs, err := validation.NewRunAs(cfg.Auth())
	if err != nil {
		return validators{}, fmt.Errorf("failed to establish RunAs validator: %w", err)
	}

	return validators{
		runAs: rs,
		jobJWT: gitlabjwt.Factory(
			env.RequiredEnv.CIJobJWT,
			env.RequiredEnv.JobID,
			env.RequiredEnv.ServerURL,
		),
	}, nil
}

// CurrentUser returns the current user.
func CurrentUser() (*user.User, error) {
	return user.Current()
}

// NewAuthorizedUser processes and identifies a local user for the GitLab CI job. The
// current environment and configuration are used to dictate how the user authorization process
// will be handled. A boolean must be provided in order to convey if the authorization flow
// is executed (job state cannot be established). Ensure the authflow boolean matches if
// jacamar w/auth is being used or not. Once the process is completed the user context is
// immutable and should only be accessed through th0e provided interface.
func NewAuthorizedUser(
	cfg configure.Configurer,
	env envparser.ExecutorEnv,
	sysLog *logrus.Entry,
	authFlow bool,
) (Authorized, error) {
	var jwtClaims gitlabjwt.Claims
	u := &UserContext{}

	vs, err := estValid(cfg, env)
	if err != nil {
		sysLog.Error(err.Error())
		return nil, err
	}

	if authFlow {
		// We only need to validate the JWT during an authorization workflow, else there is no
		// potential for dowscoping or it is running in userspace and had been previously verified.
		jwtClaims, err = vs.jobJWT.Parse()
		if err != nil {
			return UserContext{}, fmt.Errorf("unable to parse supplied CI_JOB_JWT: %w", err)
		}
		u.jwt = jwtClaims
	}

	if env.StatefulEnv.Username != "" {
		if err = u.processFromState(env.StatefulEnv, sysLog, authFlow); err != nil {
			return nil, err
		}
	} else {
		if err = u.processFlow(cfg, env, vs, authFlow); err != nil {
			sysLog.Error(fmt.Sprintf("failed to authorize user for CI job: %s", err.Error()))
			return nil, err
		}
		sysLog.Info(fmt.Sprintf("User %s authorized for CI job execution.", u.username))
	}

	if err = u.setIntIDs(); err != nil {
		return UserContext{}, err
	}

	return u, nil
}

func init() {
	estValid = establishValidators
}
