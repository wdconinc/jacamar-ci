package slurm

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/shlex"

	"gitlab.com/ecp-ci/jacamar-ci/internal/augmenter"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/execerr"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors/flux"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/batch"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/envparser"
)

func (e *executor) monitorJob(jobDone chan struct{}) {
	stopArg := e.constructStopArg()
	stopTail := make(chan struct{}, 1)

	var wg sync.WaitGroup
	wg.Add(1)

	defer close(stopTail)
	go func() {
		defer wg.Done()
		// We generate output file in previous step from local host, add arbitrary short timeout.
		err := e.mng.TailFiles([]string{e.outFile}, stopTail, 10*time.Second, e.absExec.Msg)
		if err != nil {
			e.absExec.Msg.Warn("Unable to monitor output file (%s): %s", e.outFile, err.Error())
			e.absExec.Msg.Stdout("Jacamar will attempt to cancel job (%s)", e.jobName)

			command.NoOutputCmd(e.mng.StopCmd(), stopArg)
		}
	}()

	e.mng.MonitorTermination(e.absExec.Runner, jobDone, stopArg, e.absExec.Env.ScriptDir)
	e.mng.NFSTimeout((e.absExec.Cfg.Batch()).NFSTimeout, e.absExec.Msg)

	stopTail <- struct{}{}
	wg.Wait()
}

func (e *executor) constructStopArg() string {
	args := []string{
		nameLArg + e.jobName,
	}

	if e.debug {
		args = append(args, verboseArg)
	} else {
		args = append(args, quietArg)
	}

	signal, found, err := envparser.SchedulerSignal()
	if err != nil {
		// Always fallback to default arguments if the user has provided an invalid argument.
		e.absExec.Msg.Warn("Reverting standard scancel command: ", err.Error())
	} else if found {
		e.absExec.Msg.Stdout(
			fmt.Sprintf("Using signal %s if scancel is required", signal),
		)
		args = append(args, signalLArg+signal)
	}

	if addArgs := e.additionalStopArgs(); addArgs != "" {
		args = append(args, addArgs)
	}

	return strings.Join(args, " ")
}

// verifyJobState establish the primary check using 'sacct' to ensure a jobs has "COMPLETED"
// successfully, else an error will be returned. Cases encountered where a job is still running
// will result in 'scancel' being invoked. This function will return the appropriate 'execerr'
// type (build or system) based upon the results. Its important to note that we only consider
// a "FAILED" job to be reasonable for build errors.
func (e *executor) verifyJobState() error {
	var jsc jobStateCode
	var err error

	if e.absExec.Cfg.Batch().FluxSacctReplacement {
		jsc, err = e.fluxJobState()
	} else {
		jsc, err = e.retrieveJobState()
	}

	if err != nil {
		return execerr.CustomSysError(err)
	}

	e.absExec.Msg.Notify("Slurm job %s state: %s", e.jobName, jsc.String())

	switch jsc {
	case jobPending, jobRequeued, jobResizing, jobRunning:
		command.NoOutputCmd(e.mng.StopCmd(), fmt.Sprintf("'--name=%s'", e.jobName))

		return execerr.CustomSysError(
			errors.New("job still in progress, attempting to stop"),
		)
	case jobCompleted:
		return nil
	case jobFailed:
		return e.retrieveExitCode()
	default:
		return execerr.CustomSysError(
			errors.New("job did not complete successfully"),
		)
	}
}

// waitForRunning attempts to wait until the submitted job is running.
func (e *executor) waitForRunning() error {
	// Wait briefly before making the first inquiry into job state.
	time.Sleep(e.sleepTime)

	failedSacct := 0
	for {
		if e.absExec.Runner.SigtermReceived() {
			// Indicates that a job cancellation has occurred and we can stop checking.
			return nil
		}

		jsc, err := e.retrieveJobState()
		if err != nil {
			failedSacct++

			// We only want to cause a job failure in multiple sacct commands have failed to identify
			// the job state. Cancel the job to be safe and avoid wasting resources.
			if failedSacct >= 3 {
				command.NoOutputCmd(e.mng.StopCmd(), fmt.Sprintf("'--name=%s'", e.jobName))
				e.absExec.Msg.Error(
					"Failed to monitor job %s, refer to job/system logs for details",
					e.jobName,
				)

				return err
			}
		} else {
			switch jsc {
			case jobPending, jobRequeued, jobResizing:
				continue
			case jobCompleted:
				return errors.New("job completed unexpectedly")
			case jobRunning:
				return nil
			default:
				return errors.New("job submission unsuccessful")
			}
		}

		// Wait the given time until re-running the command.
		time.Sleep(e.sleepTime)
	}
}

func (e *executor) retrieveJobID() (string, error) {
	out, err := e.mng.FileOutWrapper(e.absExec.Runner, e.jobIDFile, e.constructJobIDCommand())
	if err != nil {
		return "", fmt.Errorf("failed to identify job in queue: %s", err.Error())
	}

	jobID := string(numCharsOnly(strings.Split(out, "\n")[0]))
	if jobID == "" {
		return jobID, fmt.Errorf("no running job (%s) identified", e.jobName)
	}

	return jobID, nil
}

// constructStateCmd builds sacct or squeue command for the current job to identify its
// current state.
func (e *executor) constructStateCommand() string {
	if e.sacct {
		return e.constructGenericState("state")
	}

	// Fallback to using squeue.
	return e.constructGenericState("State")
}

// constructExitCodeCommand builds the appropriate command that can be used to retrieve
// the exit code for a given job.
func (e *executor) constructExitCodeCommand() string {
	if e.sacct {
		return e.constructGenericState("ExitCode")
	}

	// Fallback to using squeue.
	return e.constructGenericState("exit_code")
}

// constructJobIDCommand builds sacct or squeue command for the current job to identify its id.
func (e *executor) constructJobIDCommand() string {
	if e.sacct {
		return e.constructGenericState("jobid")
	}

	// Fallback to using squeue.
	return e.constructGenericState("%.18i")
}

func (e *executor) constructGenericState(format string) string {
	cmd := []string{
		e.mng.StateCmd(),
		fmt.Sprintf("--name=%s", e.jobName),
		"--noheader",
	}

	if e.sacct {
		startDate := time.Now().AddDate(0, 0, -3).Format("01/02/06")
		cmd = append(cmd, []string{
			fmt.Sprintf("--format=%s", format),
			fmt.Sprintf("--starttime=%s", startDate),
		}...)

		if e.sacctJSON {
			cmd = append(cmd, "--json")
		}
	} else {
		cmd = append(cmd, []string{
			"--states=all",
			fmt.Sprintf("--Format=%s", format),
		}...)
	}

	if addArgs := e.additionalStateArgs(); addArgs != "" {
		cmd = append(cmd, addArgs)
	}

	return strings.Join(cmd, " ")
}

// parseSacctState parses stdout from the sacct cmd to retrieve the job's state
// expected: $ sacct -n -j # --format=state
func (e *executor) parseSacctState(out string) string {
	if e.sacctJSON {
		details, err := e.unmarshalSacct(out)
		if err != nil {
			// Due the feature flag nature of 'sacct --json' support we should convey the error
			// to the user to help gather feedback. Printing the fully output from --json could
			// be difficult to parse and we can capture separately.
			e.absExec.Msg.Error("Error parsing 'sacct --json': %s", err.Error())
			return jobUnknown.String()
		}

		return details.Jobs[0].State.Current[0]
	}

	lines := strings.Split(out, "\n")
	if len(lines) > 0 {
		return strings.ToUpper(string(alphaCharsOnly(lines[0])))
	}

	return ""
}

func (e *executor) retrieveExitCode() error {
	var exitCode int

	if e.absExec.Cfg.Batch().FluxSacctReplacement {
		exitCode = e.fluxReturnCode
	} else {
		out, err := e.mng.FileOutWrapper(e.absExec.Runner, e.exitCodeFile, e.constructExitCodeCommand())
		if err != nil {
			return execerr.CustomSysError(
				fmt.Errorf("unable to obtain output via sacct: %s", out),
			)
		}

		if e.sacctJSON {
			details, err := e.unmarshalSacct(out)
			if err != nil {
				return err
			}

			exitCode = details.Jobs[0].DerivedExitCode.ReturnCode.Number
		} else {
			// ExitCodes are organized as <exit code>:<signal>.
			// In all cases we are only interested in identifying
			// the exit code, not the potential signal leading to it.
			b := numCharsOnly(strings.Split(out, ":")[0])
			exitCode, err = strconv.Atoi(string(b))
			if err != nil {
				return execerr.CustomSysError(
					errors.New("unable to parse exit code from sacct"),
				)
			}
		}
	}

	return execerr.CustomBuildError(
		exitCode,
		fmt.Errorf("job failed with exit code: %d", exitCode),
	)
}

// fluxJobState utilizes a 'flux jobs' command in order to retrieve the status for the job.
func (e *executor) fluxJobState() (jobStateCode, error) {
	jd, err := flux.RetrieveJobDetails(e.absExec, e.mng, e.jobName, e.mng.StateCmd(), e.stateFile)
	if err != nil {
		return jobUnknown, fmt.Errorf("flux job state: %w", err)
	}

	result := jd.ParseResult()
	e.fluxReturnCode = jd.ReturnCode

	e.absExec.Msg.Stdout("Job status verified with Flux: %s", result.String())

	return translateFluxResult(result), nil
}

func (e *executor) unmarshalSacct(out string) (sacctJobsDetails, error) {
	var details sacctJobsDetails
	if err := json.Unmarshal([]byte(out), &details); err != nil {
		return details, errors.New("failed to unmarshal output")
	}

	if len(details.Jobs) == 0 {
		return details, errors.New("no jobs found")
	}

	// I'm not clear on how this occurs however, we should avoid a potential panic.
	if len(details.Jobs[0].State.Current) == 0 {
		return details, errors.New("no job state could be identified")
	}

	return details, nil
}

func (e *executor) additionalStateArgs() string {
	if _, found := batch.IdentifyUserStateArgs(); found {
		// We allow user defined arguments to take priority over any default
		// arguments we may wish to inject.
		return ""
	} else if envparser.TrueEnvUserVar(envkeys.FFDisableAddArgs) {
		return ""
	}

	return identifyPotentialCluster(e.mng.UserArgs())
}

func (e *executor) additionalStopArgs() string {
	if _, found := batch.IdentifyUserStopArgs(); found {
		// We allow user defined arguments to take priority over any default
		// arguments we may wish to inject.
		return ""
	} else if envparser.TrueEnvUserVar(envkeys.FFDisableAddArgs) {
		return ""
	}

	return identifyPotentialCluster(e.mng.UserArgs())
}

//

func alphaCharsOnly(s string) (b []byte) {
	for _, v := range []byte(s) {
		if ('a' <= v && v <= 'z') ||
			('A' <= v && v <= 'Z') {
			b = append(b, v)
		}
	}

	return
}

func identifyPotentialCluster(s string) string {
	split, err := shlex.Split(s)
	if err == nil {
		for k, v := range split {
			if strings.HasPrefix(v, "--clusters") {
				return augmenter.BuildArgWithValue("--clusters", k, split)
			}

			if strings.HasPrefix(v, "-M") {
				return augmenter.BuildArgWithValue("-M", k, split)
			}
		}
	}

	return ""
}

func numCharsOnly(s string) (b []byte) {
	for _, v := range []byte(s) {
		if '0' <= v && v <= '9' {
			b = append(b, v)
		}
	}

	return
}
