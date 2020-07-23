package batch

import (
	"fmt"
	"io/ioutil"
	"os"
	"strings"
	"time"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/usertools"
)

const (
	// DefaultSleep is the duration to wait between scheduler commands/interactions.
	DefaultSleep = 30 * time.Second
)

type Manager interface {
	BatchCmd() string
	StateCmd() string
	StopCmd() string
	UserArgs() string
	NFSTimeout(string, logging.Messenger)
	UpdateJobScript(string) error
	CheckIllegalArgs() string
	TailFiles([]string, chan struct{}, time.Duration, logging.Messenger) error
}

// Settings represents generic details that can apply to all job's that are planned
// to be submitted to a supported underlying scheduling system.
type Settings struct {
	BatchCmd    string   // Command required for submission to the scheduler.
	StateCmd    string   // Command to gather job state.
	StopCmd     string   // Command to cancel a requested allocation.
	IllegalArgs []string // Arguments reserved by the executor.
}

type Job struct {
	batchCmd    string
	stateCmd    string
	stopCmd     string
	illegalArgs []string
	userArgs    []string // Arguments provided by the user.
}

func (j Job) BatchCmd() string {
	return j.batchCmd
}

func (j Job) StateCmd() string {
	return j.stateCmd
}

func (j Job) StopCmd() string {
	return j.stopCmd
}

func (j Job) UserArgs() string {
	return strings.Join(j.userArgs, " ")
}

// NFSTimeout checks the validity of the duration string supplied and pauses the current
// routine for  that period of time. Please note this is a measure to account for the
// differences presented by site network file systems.
func (j Job) NFSTimeout(duration string, msg logging.Messenger) {
	if duration != "" {
		timeout, err := time.ParseDuration(duration)
		if err != nil {
			msg.Warn("Invalid nfs_timeout configuration (%s) specified by runner configuration: %s", duration, err.Error())
		}
		time.Sleep(timeout)
	}
}

// UpdateJobScript prepares a runner generated script for usage with a scheduler,
// ensuring the script will result in the setting's appropriate shell for the
// subsequent job.
func (j Job) UpdateJobScript(file string) error {
	// NOTE: This will be refactored after we have corrected the handling of
	// job scripts via environment variables.
	in, err := ioutil.ReadFile(file)
	if err != nil {
		return err
	}
	l := strings.Split(string(in), "\n")
	if !envparser.NoBashProfile() || !envparser.EtcProfileOnly() {
		if strings.HasSuffix(l[0], "bash") {
			l[0] = l[0] + " --login"
		}
	} else if envparser.EtcProfileOnly() {
		l = append(l, "")
		copy(l[2:], l[1:])
		l[1] = "source /etc/profile"
	}

	out := strings.Join(l, "\n")
	err = ioutil.WriteFile(file, []byte(out), usertools.FilePermissions)
	return err
}

// CheckIllegalArgs compares the provided list of arguments against the scheduler
// system defined list of illegal arguments. A warning message is returned.
func (j Job) CheckIllegalArgs() (msg string) {
	var warnings string
	for i := range j.userArgs {
		for k := range j.illegalArgs {
			if strings.HasPrefix(j.userArgs[i], j.illegalArgs[k]) {
				warnings = warnings + " " + j.userArgs[i]
			}
		}
	}

	if warnings != "" {
		msg = "Illegal argument detected, may cause unwanted results. Please remove: " + warnings
	}
	return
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

// IdentifyUserArgs parses an environment provided by the custom executor.
// Will observer default SCHEDULER_PARAMETER value and warn users if nothing is found.
func identifyUserArgs(key string, msg logging.Messenger) []string {
	if key == "" {
		// Default to "SCHEDULER_PARAMETERS" unless admin defined value is present
		key = "SCHEDULER_PARAMETERS"
	}

	args := os.Getenv(key)
	if len(args) == 0 {
		msg.Warn("No %s variable detected, please check your CI job if this is unexpected.", key)
	}

	return strings.Split(args, " ")
}

func NewBatchJob(s Settings, opt configure.Batch, msg logging.Messenger) Manager {
	return Job{
		batchCmd:    PrefixSchedulerPath(s.BatchCmd, opt.SchedulerBin),
		stateCmd:    PrefixSchedulerPath(s.StateCmd, opt.SchedulerBin),
		stopCmd:     PrefixSchedulerPath(s.StopCmd, opt.SchedulerBin),
		illegalArgs: s.IllegalArgs,
		userArgs:    identifyUserArgs(opt.ArgumentsVariable, msg),
	}
}
