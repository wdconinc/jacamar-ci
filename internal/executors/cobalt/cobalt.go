package cobalt

import (
	"errors"
	"fmt"
	"os/exec"
	"sync"
	"time"

	"gitlab.com/ecp-ci/jacamar-ci/internal/batch"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logger"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
)

const (
	summaryVar = envparser.UserEnvPrefix + "COBALT_SUMMARIZE_ERRORS"
)

type executor struct {
	absExec   *executors.AbstractExecutor
	mng       batch.Manager
	outLog    string
	errLog    string
	logFile   string
	jobID     string
	sleepTime time.Duration // Sleep between scheduler integrations.
}

func (e *executor) Prepare() error {
	if e.absExec.Cfg.Batch().SchedulerBin == "" {
		_, err := exec.LookPath(batch.PrefixSchedulerPath("qsub", e.absExec.Cfg.Batch().SchedulerBin))
		if err != nil {
			return fmt.Errorf("unable to locate Cobalt (%s) in the CI environment", e.mng.BatchCmd())
		}
	}

	return nil
}

func (e *executor) Run() error {
	if e.absExec.Stage != "build_script" {
		return e.absExec.Runner.JobScriptOutput(e.absExec.ScriptPath)
	}
	return e.runCobalt()
}

func (e *executor) Cleanup() error {
	// No cobalt specific cleanup required.
	return nil
}

func (e *executor) runCobalt() error {
	if err := e.submitJob(); err != nil {
		return fmt.Errorf("error while attempting to submit job to Cobalt: %w", err)
	}
	if err := e.monitorJob(); err != nil {
		return fmt.Errorf("error while attempting to monitor job (%s): %w", e.jobID, err)
	}
	return nil
}

func (e *executor) submitJob() error {
	qsubStdin := fmt.Sprintf("%s %s", e.mng.BatchCmd(), e.mng.UserArgs())
	out, err := e.absExec.Runner.JobScriptReturn(e.absExec.ScriptPath, qsubStdin)
	if err != nil {
		return fmt.Errorf("failed to request Cobalt allocation: %s", out)
	}

	jobid, err := qsubJobID(out)
	if err != nil {
		return fmt.Errorf("failed to identify jobid from qsub stdout: %s", out)
	}
	e.jobID = jobid
	fmt.Printf("Submitted batch job %s\n", e.jobID)

	// generate expected output/error files
	e.outLog = fmt.Sprintf("%s/%s.output", e.absExec.Auth.ScriptDir(), e.jobID)
	e.errLog = fmt.Sprintf("%s/%s.error", e.absExec.Auth.ScriptDir(), e.jobID)
	createFiles([]string{e.outLog, e.errLog})

	e.logFile = fmt.Sprintf("%s/%s.cobaltlog", e.absExec.Auth.ScriptDir(), e.jobID)

	return nil
}

func cancelJob(cmd, jobID string, run runmechanisms.Runner) error {
	out, err := run.ReturnOutput(cmd + " " + jobID)
	if err != nil {
		return errors.New(out)
	}
	return nil
}

// monitorJob examines the job's output logs and status throughout duration.
func (e *executor) monitorJob() error {
	var wg sync.WaitGroup
	wg.Add(2) // outputfiles

	jobDone := make(chan struct{})
	go func() {
		defer wg.Done()
		// TODO (paulbry) make maxwait combination NFSTimeout + Scheduler Wait
		if err := e.mng.TailFiles([]string{e.outLog, e.errLog}, jobDone, 45000000000); err != nil {
			logger.Warn("Unable to monitor files, job output distrusted: %s", err.Error())
		}
	}()

	go func() {
		defer wg.Done()
		monitorTermination(jobDone, e.absExec.Runner, e.mng.StopCmd(), e.jobID)
	}()

	qstatCmd := fmt.Sprintf("%s %s", e.mng.StateCmd(), e.jobID)
	for {
		_, err := e.absExec.Runner.ReturnOutput(qstatCmd)
		if err != nil {
			break
		}
	}

	// Wait for configured NFS timeout window.
	e.mng.NFSTimeout((e.absExec.Cfg.Batch()).NFSTimeout)

	close(jobDone)
	wg.Wait()

	summarizeErrors(e.errLog, e.jobID)
	es, err := exitStatus(e.logFile)
	if err != nil {
		return fmt.Errorf("unable to identify job's final exit status (): %w", err)
	}
	fmt.Println(es)

	return nil
}

// NewExecutor generates a valid Slurm executor that fullfills the executors.Executor interface.
func NewExecutor(ae *executors.AbstractExecutor) (e *executor) {
	e = &executor{
		absExec: ae,
	}

	if ae.Stage == "build_script" {
		set := batch.Settings{
			BatchCmd:    "qsub",
			StateCmd:    "qstat",
			StopCmd:     "qdel",
			IllegalArgs: []string{"-o", "--output", "-e", "--error"},
		}
		e.mng = batch.NewBatchJob(set, ae.Cfg.Batch())

		e.sleepTime = batch.DefaultSleep
	}

	return
}

func monitorTermination(jobDone chan struct{}, run runmechanisms.Runner, stopCmd, jobID string) {
	for {
		select {
		case <-jobDone:
			return
		default:
			if run.SigtermReceived() {
				if err := cancelJob(stopCmd, jobID, run); err != nil {
					logger.Warn("Failed to cancel job (%s): %s", jobID, err.Error())
				}
				return
			}
		}
	}
}
