/*
	Package authuser (authorize user) maintins the complete authorization flow, leveraing the job's
	configuration as well as context provided by the custom exector to ensure a ValidUser is
	defined for the subsequent job.
*/

package authuser

import (
	"fmt"
	"os"
	"os/user"
	"regexp"
	"strconv"
	"strings"

	"gitlab.com/ecp-ci/hpc-executor/internal/authconfig"
	"gitlab.com/ecp-ci/hpc-executor/internal/envparser"
)

// ValidUser contains authorized user details for the current CI job
type ValidUser struct {
	Username    string // Local target validated username
	HomeDir     string // Local job user's home directory
	UID         string // Local user identifier
	GID         string // Local group identifier
	RequestUser string // Validated user(name) who is requesting access to a RunAs user
	SharedGroup string // Shared group between requesting and validated user
	BaseDir     string // Base directory for CI job and command interactions.
	BuildsDir   string // Working directory of the job will be created.
	CacheDir    string // Directory where local cache will be stored.
	ScriptDir   string // Location for script generation and command execution
}

// ProcessFlow manages all aspects of the user authorization flow, leveraging the supplied configuration as well
// as context from the custom executor. If successful a ValidUser struct will be returned.
func ProcessFlow(options authconfig.Options, env envparser.ExecutorEnv) (ValidUser, error) {
	v := &ValidUser{}

	if options.Auth.Enabled {
		err := v.validateUser(options, env)
		if err != nil {
			return ValidUser{}, fmt.Errorf("invalid authorization target user: %w", err)
		}

		usr, err := user.Current()
		if err != nil {
			return ValidUser{}, fmt.Errorf("unable to identify service user: %w", err)
		}

		// Root can be a valid GitLab account and should not be allowed to run while auth is enabled.
		// We also want to avoid letting the service user run jobs.
		if v.Username == "root" || v.UID == "0" || v.Username == usr.Username {
			return ValidUser{}, fmt.Errorf("cannot execute as %s while authorization flow is enabled", v.Username)
		}
	} else {
		if err := v.validateCurrentUser(); err != nil {
			return ValidUser{}, fmt.Errorf("unable to validate current user: %w", err)
		}
	}

	if err := v.identifyDirectories(options.Auth, env.RequiredEnv); err != nil {
		return ValidUser{}, fmt.Errorf("unable to prepare setuid data directory: %v", err)
	}

	return *v, nil
}

// ProcessFromState returns a ValidUser struct by leveraging the stateful variables established during the
// config stage and provided to subsequent stages by the custom executor. No auth data is reconfirmed
// as part of this process.
func ProcessFromState(state envparser.StatefulEnv) (ValidUser, error) {
	usr, err := user.Lookup(state.Username)
	if err != nil {
		return ValidUser{}, fmt.Errorf("unable to perform user lookup: %w", err)
	}

	return ValidUser{
		HomeDir:     usr.HomeDir,
		UID:         usr.Uid,
		GID:         usr.Gid,
		Username:    state.Username,
		RequestUser: state.RequestUser,
		SharedGroup: state.SharedGroup,
		BaseDir:     state.BaseDir,
		BuildsDir:   state.BuildsDir,
		CacheDir:    state.CacheDir,
		ScriptDir:   state.ScriptDir,
	}, nil
}

// validateCurrentUser updates required ValidUser accordingly. This it to be used when auth is not enabled.
func (v *ValidUser) validateCurrentUser() error {
	usr, err := user.Current()
	if err != nil {
		return err
	}

	v.Username = usr.Username
	v.HomeDir = usr.HomeDir
	v.UID = usr.Uid
	v.GID = usr.Gid

	return nil
}

func (v *ValidUser) validateUser(options authconfig.Options, env envparser.ExecutorEnv) error {
	gitlabUser := env.RequiredEnv.UserLogin
	err := v.checkLists(options.Auth, gitlabUser)
	if err != nil {
		return err
	}

	if options.Auth.RunAs.Enabled {
		runAsUser, err := getRunAsUser(options.Auth.RunAs.RunAsVariable)
		if err != nil {
			return fmt.Errorf("unable to use provided service account: %v", err)
		}

		// Currently confirmed user is identified as a validated user requesting a service account.
		v.RequestUser = v.Username

		gitlabUser, err = v.validateRunAs(gitlabUser, runAsUser, options.Auth.RunAs.ValidationScript, env.RequiredEnv.JobID)
		if err != nil {
			return err
		}
	}

	// Check defined whitelist or blacklist (final uid before job execution).
	err = v.checkLists(options.Auth, gitlabUser)
	if err != nil {
		return err
	}

	return nil
}

// checkLists verifies all whitelist/blacklist logic is observed. It in turn ensures
// aspects that the ValidUser has been updated (username, uid, gid, and homedir only).
func (v *ValidUser) checkLists(auth authconfig.Auth, gitlabUser string) error {
	target, groups, err := lookupUser(gitlabUser)
	if err != nil {
		return err
	}

	// verify shell whitelist
	if err := validateShell(auth.ShellWhitelist, target.Uid, target.Username); err != nil {
		return err
	}

	if err := validateWBLists(auth, target, groups); err != nil {
		return err
	}

	v.UID = target.Uid
	v.GID = target.Gid
	v.Username = target.Username
	v.HomeDir = target.HomeDir

	return nil
}

// lookupUser checks the local system for the declared user and group memberships.
func lookupUser(username string) (usr *user.User, groups []string, err error) {
	usr, err = user.Lookup(username)
	if err != nil {
		return nil, nil, fmt.Errorf("unable to perform user lookup on %s: %w", username, err)
	}

	groupids, err := usr.GroupIds()
	if err != nil {
		return nil, nil, fmt.Errorf("unable to identify groups that user %s is a member of: %w", username, err)
	}
	for _, gid := range groupids {
		groupptr, _ := user.LookupGroupId(gid)
		group := *groupptr
		groups = append(groups, group.Name)
	}

	return
}

func getRunAsUser(runAsKey string) (string, error) {
	runAsUser := ""
	if runAsKey != "" {
		runAsUser = strings.TrimSpace(os.Getenv(runAsKey))
	}
	if err := checkUserName(runAsUser); err != nil {
		return "", err
	}

	return runAsUser, nil
}

// checkUsername examines the provided username for validity based
// upon adduser(8) caveats.
func checkUserName(in string) error {
	v := regexp.MustCompile(`^([a-z_][a-z0-9_]{0,31})$`)
	check := v.FindAllString(in, 1)
	if len(check) != 0 || in == "" {
		return nil
	}
	return fmt.Errorf("invalid username detected")
}

// IntegerID returns the valid user's UID, GID as integer values.
func (v *ValidUser) IntegerID() (int, int, error) {
	uid, err := strconv.Atoi(v.UID)
	if err != nil {
		return -1, -1, fmt.Errorf(fmt.Sprintf("unable to convert valid user's UID (%s)", v.UID))
	}
	gid, err := strconv.Atoi(v.GID)
	if err != nil {
		return -1, -1, fmt.Errorf(fmt.Sprintf("unable to convert valid user's GID (%s)", v.GID))
	}

	return uid, gid, nil
}
