package batch

import (
	"fmt"
	"os"
	"strings"
	"time"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
	"gitlab.com/ecp-ci/jacamar-ci/internal/usertools"
)

const (
	// defaultSleep is the duration to wait between scheduler commands/interactions.
	defaultSleep = 30 * time.Second
)

// Manager defines a shared set of procedures that can be leveraged by any
// supported batch executor.
type Manager interface {
	// BatchCmd returns the command for submitting to the scheduler.
	BatchCmd(args string) string
	// StateCmd returns the command to obtaining a job's status from the scheduler. Including
	// any default arguments an administrator has configured.
	StateCmd() string
	// StopCmd returns the command used to stop a currently scheduled job.
	StopCmd() string
	// UserArgs returns all user defined argument for submission to the scheduler.
	UserArgs() string
	// NFSTimeout checks the validity of the duration string supplied and pauses the current
	// routine for  that period of time. Please note this is a measure to account for the
	// differences presented by site network file systems.
	NFSTimeout(duration string, msg logging.Messenger)
	// TailFiles monitors all files supplied until either an end of file is reached, error
	// encountered,  or channel done sent. Expected maximum time is the configured
	// nfs_timeout (time duration string) and potential the maximum wait that could be
	// required for the files to be available for tailing. Output from these files is
	// piped exclusively to stdout.
	TailFiles(
		filenames []string,
		done chan struct{},
		maxWait time.Duration,
		msg logging.Messenger,
	) error
	// MonitorTermination checks the job context until either closed a empty struct
	// signals completion. If context is done, scheduler job is canceled.
	MonitorTermination(
		runner runmechanisms.Runner,
		jobsDone chan struct{},
		stopArg, scriptDir string,
	)
	// FileOutWrapper provides a wrapper for Runner.FileOutput while also
	// introducing debug logging for each request.
	FileOutWrapper(
		run runmechanisms.Runner,
		filename, stdin string,
	) (string, error)
	// NoScriptMsg is a helper to notify users that GitLab scripts will not be
	// observed during the current stage.
	NoScriptMsg()
	// CommandUserWarning provides a generic warning message to a user meant to
	// assist in highlighting the output from a failed scheduler command coupled
	// with helpful troubleshooting steps.
	CommandUserWarning()
}

// Settings represents generic details that can apply to all job's that are planned
// to be submitted to a supported underlying scheduling system.
type Settings struct {
	// BatchCmd required for submission to the scheduler.
	BatchCmd string
	// StateCmd to gather job state.
	StateCmd string
	// StopCmd to cancel a requested allocation.
	StopCmd string
	// IllegalArgs reserved by the executor.
	IllegalArgs []string
}

// Job represents details/configurations associated with any batch executor
// that are established at the start of a CI job.
type Job struct {
	batchCmd string
	stateCmd string
	stopCmd  string
	userArgs string
	envVars  []string
	// debugLogs indicates if additional logging should be conveyed for commands
	// that are subject to problematic behavior based upon configuration/version
	// changes we are currently unable to account for.
	debugLogs bool
	msg       logging.Messenger
}

func (j Job) BatchCmd(args string) string {
	var sb strings.Builder

	for _, kv := range j.envVars {
		sb.WriteString("export " + kv + " && ")
	}

	sb.WriteString(j.batchCmd)
	if args != "" {
		sb.WriteString(" " + args)
	}

	return sb.String()
}

func (j Job) StateCmd() string {
	stateArgs, _ := IdentifyUserStateArgs()
	if stateArgs == "" {
		return j.stateCmd
	}

	return j.stateCmd + " " + stateArgs
}

func (j Job) StopCmd() string {
	stopArgs, _ := IdentifyUserStopArgs()
	if stopArgs == "" {
		return j.stopCmd
	}

	return j.stopCmd + " " + stopArgs
}

func (j Job) UserArgs() string {
	return j.userArgs
}

func (j Job) NFSTimeout(duration string, msg logging.Messenger) {
	if duration != "" {
		timeout, err := time.ParseDuration(duration)
		if err != nil {
			msg.Warn(
				"Invalid nfs_timeout configuration specified by runner configuration: %s",
				err.Error(),
			)
		}
		time.Sleep(timeout)
	}
}

func (j Job) MonitorTermination(
	runner runmechanisms.Runner,
	jobsDone chan struct{},
	stopArg, scriptDir string,
) {
	ctx := runner.RequestContext()

	select {
	case <-jobsDone:
		return
	case <-ctx.Done():
		/* #nosec */
		// file only created in userspace
		f, fileErr := os.OpenFile(
			scriptDir+"/sigterm.log",
			os.O_CREATE|os.O_RDWR|os.O_APPEND,
			usertools.OwnerPermissions,
		)

		// If we are able to open a log file print debug information, cleanup phase
		// will remove these details if configuration allows for it.
		if fileErr == nil {
			defer func() {
				// Any error encountered should not be observed as the program
				// is already beginning to shut down due to the signal encountered.
				_ = f.Close()
			}()

			_, _ = fmt.Fprintf(
				f,
				"Signal captured, attempting to cancel job (%s %s)\n",
				j.stopCmd,
				stopArg,
			)
		}

		out, err := runner.ReturnOutput(fmt.Sprintf("%s %s", j.stopCmd, stopArg))
		if fileErr == nil {
			if err != nil {
				_, _ = fmt.Fprintf(f, "command error: %s\n", err.Error())
			}
			_, _ = fmt.Fprintf(f, "command output: %s\n", out)
		}

		return
	}
}

func (j Job) FileOutWrapper(
	run runmechanisms.Runner,
	filename, stdin string,
) (string, error) {
	out, err := run.FileOutput(filename, stdin)
	if j.debugLogs {
		if err == nil {
			j.msg.Notify("Successful scheduler request: %s", stdin)
		} else {
			j.msg.Warn("Failed scheduler request: %s", stdin)
		}

		j.msg.Stdout(out)
	}

	return out, err
}

func (j Job) NoScriptMsg() {
	j.msg.Stdout("Be advised no before_script+script will be run in this job")
}

func (j Job) CommandUserWarning() {
	j.msg.Warn("An interaction with the scheduler has failed unexpectedly. This may be caused by underlying Bash " +
		"profile configurations or system status. Please consider the following troubleshooting steps:")
	j.msg.Warn("\t* Enable debugging by adding the variable `%s=1` to your CI job. Review the output for additional information.", envkeys.SchedulerDebug)
	j.msg.Warn("\t* Observe the %s=1 in your profile's login/logout scripts to bypass potentially problematic Bash operations.", envkeys.JacamarShell)
	j.msg.Warn("\t* Check the system status to ensure it is operational and not undergoing maintenance or downtime.")
	j.msg.Warn("\t* If the issue persists, please report it to the Jacamar CI issues board for further assistance.")
}

//

// CommandDelay returns either a parsed duration (configure.batch.command_delay) or
// warns the user regarding the incorrect configuration and the default 30s time. If
// not duration is provided then the default time is returned without warning.
func CommandDelay(duration string, msg logging.Messenger) time.Duration {
	if duration != "" {
		timeout, err := time.ParseDuration(duration)
		if err == nil {
			return timeout
		}
		msg.Warn(
			"Invalid command_delay specified by runner configuration: %s",
			err.Error(),
		)
	}

	return defaultSleep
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

func SchedulerDebugLogs() bool {
	return envparser.TrueEnvUserVar(envkeys.SchedulerDebug)
}

// NewBatchJob uses the configuration and baseline Settings to establish an interface for
// managing a scheduled CI job. At the same time warning messages will be created when
// potentially undesirable states (e.g. illegal arguments or missing parameters)
// are encountered.
func NewBatchJob(s Settings, opt configure.Batch, msg logging.Messenger) (Manager, error) {
	userArgs, err := constructUserArgs(s, opt, msg)
	if err != nil {
		return nil, fmt.Errorf("failed to construct scheduler args: %w", err)
	}

	debugLogs := SchedulerDebugLogs()
	if debugLogs {
		msg.Notify(
			"%s enabled, additional logs relating to scheduler interactions will be captured",
			envkeys.SchedulerDebug,
		)
	}

	return Job{
		batchCmd:  PrefixSchedulerPath(s.BatchCmd, opt.SchedulerBin),
		stateCmd:  PrefixSchedulerPath(s.StateCmd, opt.SchedulerBin),
		stopCmd:   PrefixSchedulerPath(s.StopCmd, opt.SchedulerBin),
		userArgs:  userArgs,
		envVars:   opt.EnvVars,
		debugLogs: debugLogs,
		msg:       msg,
	}, nil
}
