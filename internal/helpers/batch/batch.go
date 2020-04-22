/*
	Add LICENSE details

	Package batch ???
	TODO (paulbry) document
*/

package batch

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"gitlab.com/ecp-ci/hpc-executor/internal/logger"
)

// BatchSubmission represents details and grants access to appropriate functions
// that offer supprot to all executor interfaces that seek to interact with
// an underlying scheduling system.
type Submission struct {
	BatchCmd    string   // Command required for submission to the scheduler.
	StateCmd    string   // Command to gather job state.
	StopCmd     string   // Command to cancel a requested allocation.
	IllegalArgs []string // Arguments reserved by the executor.
	UserArgs    []string // Arguments provided by the user.
	JobID       string   // ID provided by the scheduler for the running job.
	CopyLogsDir string   // Copy scheduler logs (by user) into target directory.
}

// IllegalArgs compares the provided list of arguments against the scheduler system
// defined list of illegal arguments. A warning messages printed.
func (s Submission) CheckIllegalArgs() {
	var warnings string
	for i := range s.UserArgs {
		for k := range s.IllegalArgs {
			if strings.HasPrefix(s.UserArgs[i], s.IllegalArgs[k]) {
				warnings = fmt.Sprintf("%s %s", warnings, s.UserArgs[i])
			}
		}
	}

	if warnings != "" {
		logger.Warn(fmt.Sprintf("illegal argument may cause unwanted results, please remove: %s", warnings))
	}
}

// GetUserArgs parses an environment provided by the custom executor for the admin defined key.
// Will observer default SCHEDULER_PARAMETER value and warn users if nothing is found.
func GetUserArgs(key string) []string {
	if key == "" {
		// Default to "SCHEDULER_PARAMETERS" unless admin defined value is present
		key = "SCHEDULER_PARAMETERS"
	}

	args := os.Getenv(key)
	if len(args) == 0 {
		logger.Warn("No %s variable detected, please check your CI job if this is unexpected.", key)
	}

	return strings.Split(args, " ")
}

// PrefixSchedulerPath returns the full path to an application by checking for the admin
// defined SchedulerBin. THe validity of the SchedulerBin is not checked.
func PrefixSchedulerPath(app, path string) string {
	if strings.HasSuffix(path, "/") {
		return fmt.Sprintf("%s%s", path, app)
	} else if path != "" {
		return fmt.Sprintf("%s/%s", path, app)
	}

	return app
}

// UpdateBatchScript prepares a runner generated script for usage with a scheduler.
func UpdateBatchScript(script *string) {
	r := regexp.MustCompile(`\:\s\|\seval.*'`)
	s := r.FindStringSubmatch(*script)
	*script = s[0]
}

// NFSTimeout checks the validity of the duration string supplied and pauses the current
// routine for  that period of time. Please note this is a measure to account for the
// differences presented by site network file systems.
// TODO (paulbry) investigate options that will offer a better solution?
func NFSTimeout(duration string) {
	if duration != "" {
		timeout, err := time.ParseDuration(duration)
		if err != nil {
			logger.Warn("Invalid nfs_timeout configuration (%s) specified by runner configuration: %s", duration, err.Error())
		}
		time.Sleep(timeout)
	}
}
