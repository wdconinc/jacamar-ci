package authuser

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strconv"

	"github.com/sirupsen/logrus"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser/validation"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

// processFlow manages all aspects of the user authorization flow, leveraging the supplied
// configuration as well as context from the custom executor. The process supporting this will
// ensure the entire authorization flow is strictly observed, as  such it is recommended to
// leverage stateful variables to store key aspects of the user context after a successful
// authorization. Any issues encountered during this process will results in an error returned.
// Though steps are taken to return a safe error externally defined scripts/syscall are made
// that may return more information than required. It is strongly advised that the error message
// presented to a CI user only inform them of the general failures and more details are logged
// by the privileged user.
func (u *UserContext) processFlow(
	cfg configure.Configurer,
	env envparser.ExecutorEnv,
	valid validators,
	authFlow bool,
) error {
	auth := cfg.Auth()

	if authFlow {
		err := u.validateUser(auth, valid)
		if err != nil {
			return fmt.Errorf("invalid authorization target user: %w", err)
		}

		// Root can be a valid GitLab account and should not be allowed to run while auth is
		// enabled and a non standard downscope has been identified we enforce not using it
		// of the current service account.
		if err := u.checkUserContext(auth); err != nil {
			return err
		}
	} else {
		if err := u.validateCurrentUser(); err != nil {
			return fmt.Errorf("unable to validate current user: %w", err)
		}
	}

	if err := u.identifyDirectories(cfg.General(), env.RequiredEnv); err != nil {
		return fmt.Errorf("unable to identify target directories: %w", err)
	}

	return nil
}

// processFromState updates a UserContext struct by leveraging the stateful variables established
// during the config stage and provided to subsequent stages by the custom executor. No auth data
// is reconfirmed as part of this process.
func (u *UserContext) processFromState(s envparser.StatefulEnv, sysLog *logrus.Entry, authFlow bool) error {
	usr, err := user.Lookup(s.Username)
	if err != nil {
		return err
	}

	groups, err := groupIDs(usr)
	if err != nil {
		return err
	}

	u.homeDir = usr.HomeDir
	u.uid = usr.Uid
	u.gid = usr.Gid
	u.username = s.Username
	u.groups = groups
	// Resolve any variables that remain in the file paths, only in userspace.
	u.baseDir = resolveDir(s.BaseDir, authFlow)
	u.buildsDir = resolveDir(s.BuildsDir, authFlow)
	u.cacheDir = resolveDir(s.CacheDir, authFlow)
	u.scriptDir = resolveDir(s.ScriptDir, authFlow)

	sysLog.Debug(fmt.Sprintf("user context %s processed from job state", u.username))

	return nil
}

func groupIDs(usr *user.User) (groups []uint32, err error) {
	groupids, err := usr.GroupIds()
	if err != nil {
		return
	}

	for _, sGID := range groupids {
		var iGID int
		iGID, err = strconv.Atoi(sGID)
		if err != nil {
			return
		}
		groups = append(groups, uint32(iGID))
	}

	return groups, err
}

func resolveDir(dir string, authFlow bool) string {
	if authFlow {
		return dir
	}

	return filepath.Clean(os.ExpandEnv(dir))
}

// validateCurrentUser updates required UserContext accordingly. This it to
// be used when authorization flow is not enabled.
func (u *UserContext) validateCurrentUser() error {
	usr, err := user.Current()
	if err != nil {
		return err
	}

	groups, err := groupIDs(usr)
	if err != nil {
		return err
	}

	u.username = usr.Username
	u.homeDir = usr.HomeDir
	u.uid = usr.Uid
	u.gid = usr.Gid
	u.groups = groups

	return nil
}

func (u *UserContext) validateUser(auth configure.Auth, valid validators) error {
	u.username = u.jwt.UserLogin
	u.gitlabAccount = u.jwt.UserLogin

	if auth.ListsPreValidation {
		if err := u.checkLists(auth); err != nil {
			return err
		}
	}

	if valid.runAs != nil {
		if err := u.processRunAs(valid.runAs); err != nil {
			return err
		}
	}

	// Check defined allowlist or blocklist (final uid before job execution).
	if err := u.checkLists(auth); err != nil {
		return err
	}

	return u.establishGroups()
}

func (u *UserContext) processRunAs(vra validation.RunAsValidator) error {
	override, err := vra.Execute(u.jwt, u.username)
	if err != nil {
		return err
	}

	u.username = override.Username
	u.gitlabAccount = override.GitLabAccount

	return nil
}

// checkLists verifies all allowlist/blocklist logic is observed. It in turn ensures
// aspects that the UserContext has been updated (username, uid, gid, and homedir only).
func (u *UserContext) checkLists(auth configure.Auth) error {
	target, groups, err := lookupUser(u.username, auth)
	if err != nil {
		return err
	}

	// verify shell allowlist
	if err := validateShell(auth.ShellAllowlist, target.Uid, target.Username); err != nil {
		return err
	}

	if err := validateABLists(auth, target, groups); err != nil {
		return err
	}

	u.uid = target.Uid
	u.gid = target.Gid
	u.homeDir = target.HomeDir

	return nil
}

// establishGroups within the validation works uses the authorized target user to create
// a list of groups they belong to and update the UserContext accordingly.
func (u *UserContext) establishGroups() error {
	usr, err := user.Lookup(u.username)
	if err != nil {
		return err
	}

	groups, err := groupIDs(usr)
	if err != nil {
		return err
	}
	u.groups = groups

	return nil
}

// lookupUser checks the local system for the declared user and group memberships.
func lookupUser(username string, auth configure.Auth) (usr *user.User, groups []string, err error) {
	usr, err = user.Lookup(username)
	if err != nil {
		return nil, nil, fmt.Errorf(
			"unable to identify (user.Lookup) on %s, please verify their existence on the system",
			username,
		)
	}

	if len(auth.GroupAllowlist) > 0 || len(auth.GroupBlocklist) > 0 {
		groupids, err := usr.GroupIds()
		if err != nil {
			return nil, nil, fmt.Errorf(
				"unable to identify groups (usr.GroupIds) that user %s is a member of",
				username,
			)
		}
		for _, gid := range groupids {
			groupptr, err := user.LookupGroupId(gid)
			if err != nil {
				return nil, []string{}, fmt.Errorf("unable to lookup group id %s: %w", gid, err)
			}
			group := *groupptr
			groups = append(groups, group.Name)
		}
	}

	return usr, groups, nil
}

func (u *UserContext) checkUserContext(auth configure.Auth) error {
	if auth.Downscope != "" {
		usr, err := user.Current()
		if err != nil {
			return fmt.Errorf("unable to identify service user: %w", err)
		}

		// We only need to enforce limitations on the user when a supported
		// downscoping mechanism is configured.
		if (u.username == "root" || u.uid == "0") ||
			(u.username == usr.Username && auth.Downscope != "none") {
			return fmt.Errorf("cannot execute as %s while authorization is enforced", u.username)
		}
	}

	return nil
}

func (u *UserContext) setIntIDs() error {
	iUid, err := strconv.Atoi(u.uid)
	if err != nil {
		return fmt.Errorf("unable to convert valid user's UID (%s)", u.uid)
	}
	iGid, err := strconv.Atoi(u.gid)
	if err != nil {
		return fmt.Errorf("unable to convert valid user's GID (%s)", u.gid)
	}

	u.iUid = iUid
	u.iGid = iGid

	return nil
}
