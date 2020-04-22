/*
	Add LICENSE details
*/

package authuser

import (
	"fmt"
	"os/user"

	"gitlab.com/ecp-ci/hpc-executor/internal/authconfig"
	"gitlab.com/ecp-ci/hpc-executor/internal/authuser/pwshell"
)

// validateShell returns an error if the ValidUser's shell is not
// found in the admin defined whitelist. If the list is empty no error is returned.
func validateShell(shells []string, uid, username string) error {
	if len(shells) != 0 {
		userShell, err := pwshell.FetchShell(uid)
		if err != nil {
			return fmt.Errorf("unable to obtain user defined shell: %w", err)
		}

		for _, val := range shells {
			if val == userShell {
				return nil
			}
		}
		return fmt.Errorf("invalid shell (%s) detected user %s", userShell, username)
	}

	return nil
}

// validateWBLists manage the whitelist/blacklist implementation. All lists are established in the job configuration:
// 	- user_whitelist: An authoritative list of users who can execute CI jobs.
// 	- user_blacklist: A list of usernames that are not allowed to run CI jobs. More authoritative than group lists, but can be overridden by UserWhitelist.
// 	- groups_whitelist: A list of groups that are allowed to run CI jobs. Least authoritative
// 	- groups_blacklist: A list of groups that are not allowed to run CI jobs.
// If any defined list would prevent the target user from executing a job, an error will be returned.
func validateWBLists(auth authconfig.Auth, target *user.User, userGroups []string) error {
	if contains(auth.UserWhitelist, target.Username) {
		return nil
	} else if contains(auth.UserBlacklist, target.Username) {
		return fmt.Errorf("the logged in user, %s, is not in the user whitelist and is in the user blacklist", target.Username)
	} else if checkGroupBlacklist(auth.GroupBlacklist, userGroups) {
		return fmt.Errorf("the logged in user, %s, is not on the user whitelist and is a member of blacklisted", target.Username)
	} else if checkGroupWhitelist(auth.GroupWhitelist, userGroups) {
		return nil
	}

	return fmt.Errorf("a group whitelist exists, but the user %s is not a member of any group", userGroups)
}

// checkGroupWhitelist checks if the user is in any group that is a member of the groups whitelist.
func checkGroupWhitelist(groupWhitelist, userGroups []string) bool {
	if len(groupWhitelist) == 0 {
		return true
	}

	for _, userGroup := range userGroups {
		if contains(groupWhitelist, userGroup) {
			return true
		}
	}
	return false
}

// checkGroupBlacklist checks if the user is any group that is a member of the groups blacklist,
// return all shared groups.
func checkGroupBlacklist(groupBlacklist, userGroups []string) bool {
	if len(groupBlacklist) == 0 {
		return false
	}

	var sharedGroups []string
	for _, userGroup := range userGroups {
		if contains(groupBlacklist, userGroup) {
			sharedGroups = append(sharedGroups, userGroup)
		}
	}
	return len(sharedGroups) > 0
}

// check if an item exists in a list of items, return true if it does.
func contains(list []string, item string) bool {
	for _, x := range list {
		if x == item {
			return true
		}
	}
	return false
}
