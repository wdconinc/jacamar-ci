package authuser

import (
	"fmt"
	"os"
	"os/user"
	"regexp"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

// processFlow manages all aspects of the user authorization flow, leveraging the supplied configuration as well
// as context from the custom executor. If successful a ValidUser struct will be returned.
func processFlow(auth configure.Auth, env envparser.ExecutorEnv, general configure.General) (ValidUser, error) {
	v := &ValidUser{}

	if auth.Enabled {
		err := v.validateUser(auth, env)
		if err != nil {
			return ValidUser{}, fmt.Errorf("invalid authorization target user: %w", err)
		}

		usr, err := user.Current()
		if err != nil {
			return ValidUser{}, fmt.Errorf("unable to identify service user: %w", err)
		}

		// Root can be a valid GitLab account and should not be allowed to run while auth is enabled.
		// We also want to avoid letting the service user run jobs.
		if v.username == "root" || v.uid == "0" || v.username == usr.Username {
			return ValidUser{}, fmt.Errorf("cannot execute as %s while authorization flow is enabled", v.username)
		}
	} else {
		if err := v.validateCurrentUser(); err != nil {
			return ValidUser{}, fmt.Errorf("unable to validate current user: %w", err)
		}
	}

	if err := v.identifyDirectories(general.DataDir, env.RequiredEnv); err != nil {
		return ValidUser{}, fmt.Errorf("unable to prepare setuid data directory: %v", err)
	}

	return *v, nil
}

// processFromState returns a ValidUser struct by leveraging the stateful variables established during the
// config stage and provided to subsequent stages by the custom executor. No auth data is reconfirmed
// as part of this process.
func processFromState(s envparser.StatefulEnv) (ValidUser, error) {
	usr, err := user.Lookup(s.Username)
	if err != nil {
		return ValidUser{}, fmt.Errorf("unable to perform user lookup: %w", err)
	}

	return ValidUser{
		homeDir:     usr.HomeDir,
		uid:         usr.Uid,
		gid:         usr.Gid,
		username:    s.Username,
		requestUser: s.RequestUser,
		sharedGroup: s.SharedGroup,
		baseDir:     s.BaseDir,
		buildsDir:   s.BuildsDir,
		cacheDir:    s.CacheDir,
		scriptDir:   s.ScriptDir,
	}, nil
}

// validateCurrentUser updates required ValidUser accordingly. This it to be used when auth is not enabled.
func (v *ValidUser) validateCurrentUser() error {
	usr, err := user.Current()
	if err != nil {
		return err
	}

	v.username = usr.Username
	v.homeDir = usr.HomeDir
	v.uid = usr.Uid
	v.gid = usr.Gid

	return nil
}

func (v *ValidUser) validateUser(auth configure.Auth, env envparser.ExecutorEnv) error {
	gitlabUser := env.RequiredEnv.UserLogin
	if err := v.checkLists(auth, gitlabUser); err != nil {
		return err
	}

	if auth.RunAs.Enabled {
		runAsUser, err := getRunAsUser(auth.RunAs.RunAsVariable)
		if err != nil {
			return fmt.Errorf("unable to use provided service account: %v", err)
		}

		// Currently confirmed user is identified as a validated user requesting a service account.
		v.requestUser = v.username

		gitlabUser, err = v.validateRunAs(gitlabUser, runAsUser, auth.RunAs.ValidationScript, env.RequiredEnv.JobID)
		if err != nil {
			return err
		}
	}

	// Check defined whitelist or blacklist (final uid before job execution).
	if err := v.checkLists(auth, gitlabUser); err != nil {
		return err
	}

	return nil
}

// checkLists verifies all whitelist/blacklist logic is observed. It in turn ensures
// aspects that the ValidUser has been updated (username, uid, gid, and homedir only).
func (v *ValidUser) checkLists(auth configure.Auth, gitlabUser string) error {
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

	v.uid = target.Uid
	v.gid = target.Gid
	v.username = target.Username
	v.homeDir = target.HomeDir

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
