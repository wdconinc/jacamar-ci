// Package authuser (authorize user) maintains the interface for the complete authorization
// flow, leveraging the job's configuration as well as context provided by the custom executor
// to ensure a fully authorized user is identified for the CI job.
package authuser

import (
	"fmt"
	"os/user"
	"strconv"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser/validation"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/gitlabjwt"
)

// Authorized implements an interface allowing read-only access to the established user
// context. All information is identified during a job's configuration stage and remains
// consistent throughout the life of the job.
type Authorized interface {
	// CIUser returns a completely authorized user context.
	CIUser() UserContext
	// BuildState populates and return the StatefulEnv.
	BuildState() envparser.StatefulEnv
	// PrepareNotification returns details on the current job's validated user to
	// used in the prepare message.
	PrepareNotification() string
	// JobJWT returns a subset of the claims from a validated JSON web token  associated
	// with the  current CI job. This is only present when authorization has not been disabled.
	JobJWT() gitlabjwt.Claims
}

// UserContext contains validated user details for the current CI job.
type UserContext struct {
	Username string
	HomeDir  string
	UID      int
	GID      int
	// Groups all supplementary unix groups assigned to the user.
	Groups []uint32
	// BaseDir directory for CI job and command interactions.
	BaseDir string
	// BuildsDir is the working directory created on the local file system.
	BuildsDir string
	// CacheDir is the working directory created on the local file system.
	CacheDir string
	// ScriptDir is the directory for script storage and command execution.
	ScriptDir string
	// GitlabAccount identifies the user's target GitLab account for usage during the config_exec
	// stage only! This account name may be a service account based upon any override provided
	// through the RunAs functionality.
	GitlabAccount string
	// DataDirOverride proposed override for configured data_dir.
	DataDirOverride string
}

// CurrentUser returns the current user.
func CurrentUser() (*user.User, error) {
	return user.Current()
}

// ProcessFromState update basic UserContext using the supplied user object in conjunction
// with Stateful environment variables identified.
func ProcessFromState(usr *user.User, s envparser.StatefulEnv) (u UserContext, err error) {
	u.Username = usr.Username
	u.HomeDir = usr.HomeDir
	u.Username = s.Username
	u.BaseDir = s.BaseDir
	u.BuildsDir = s.BuildsDir
	u.CacheDir = s.CacheDir
	u.ScriptDir = s.ScriptDir

	err = SetIntIDs(usr.Uid, usr.Gid, &u)

	return
}

// SetIntIDs converts the supplied uid & gid to integers and updates the UserContext.
func SetIntIDs(uid, gid string, u *UserContext) error {
	iUid, err := strconv.Atoi(uid)
	if err != nil {
		return fmt.Errorf("unable to convert valid user's UID (%s)", uid)
	}
	iGid, err := strconv.Atoi(gid)
	if err != nil {
		return fmt.Errorf("unable to convert valid user's GID (%s)", gid)
	}

	u.UID = iUid
	u.GID = iGid

	return nil
}

// VerifySetJWT using the supplied validator, check to ensure the JWT is signed and contains
// an expected payload. Update the UserContext accordingly.
func VerifySetJWT(jobJWT gitlabjwt.Validator) (gitlabjwt.Claims, error) {
	jwtClaims, err := jobJWT.Parse()
	if err != nil {
		return gitlabjwt.Claims{}, fmt.Errorf("unable to parse supplied CI_JOB_JWT: %w", err)
	}

	return jwtClaims, nil
}

type Validators struct {
	RunAs  validation.RunAsValidator
	JobJWT gitlabjwt.Validator
}

// EstablishValidators create a series of Validators based upon configuration and identifiable job context.
func EstablishValidators(opt configure.Options, env envparser.ExecutorEnv) (Validators, error) {
	rs, err := validation.NewRunAs(opt.Auth)
	if err != nil {
		return Validators{}, fmt.Errorf("failed to establish RunAs validator: %w", err)
	}

	return Validators{
		RunAs: rs,
		JobJWT: gitlabjwt.Factory(
			env.RequiredEnv.CIJobJWT,
			env.RequiredEnv.JobID,
			env.RequiredEnv.ServerURL,
		),
	}, nil
}
