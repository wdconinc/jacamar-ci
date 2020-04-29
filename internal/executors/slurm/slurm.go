package slurm

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"gitlab.com/ecp-ci/hpc-executor/internal/batch"
	"gitlab.com/ecp-ci/hpc-executor/internal/executors"
	"gitlab.com/ecp-ci/hpc-executor/internal/logger"
	"gitlab.com/ecp-ci/hpc-executor/internal/runmechanisms"
)

type executor struct {
	absExec   *executors.AbstractExecutor
	sched     batch.Submission
	jobID     string
	outFile   string
	sleepTime time.Duration // Sleep between scheduler interactions.
}

const (
	// completeingTimeout is the timeout enforced for jobs stuck in a completing state.
	completingTimeout = 5 * time.Minute
)

func (e *executor) Prepare() error {
	_, err := exec.LookPath(e.sched.BatchCmd)
	if err != nil {
		return fmt.Errorf("unable to locate Slurm (%s) in the CI environment", e.sched.BatchCmd)
	}

	return nil
}

func (e *executor) Run() error {
	if e.absExec.Stage != "build_script" {
		script, err := executors.ReadJobScript(e.absExec.ScriptPath)
		if err != nil {
			return fmt.Errorf("unable to load job script: %s", err)
		}
		return e.absExec.RunMech.RunWithOutput(script)
	}
	return e.runSlurm()
}

func (e *executor) Cleanup() error {
	// No slurm specific cleanup required.
	return nil
}

func cancelJob(cmd, jobID string, run runmechanisms.RunMechanism) error {
	out, err := run.RunReturnOutput(cmd + " " + jobID)
	if err != nil {
		return errors.New(out)
	}
	return nil
}

func (e *executor) runSlurm() error {
	if err := e.submitJob(); err != nil {
		return fmt.Errorf("error while attempting to submit job to Slurm: %w", err)
	}
	if err := e.monitorJob(); err != nil {
		return fmt.Errorf("error while attempting to monitor job (%s): %w", e.jobID, err)
	}
	return nil
}

// submitJob schedules the job with the underlying Slurm application, capturing the JobID in the process.
func (e *executor) submitJob() error {
	sbatchStdin := fmt.Sprintf("%s %s %s", e.sched.BatchCmd, e.sched.JobArgs, e.absExec.ScriptPath)
	out, err := e.absExec.RunMech.RunReturnOutput(sbatchStdin)
	if err != nil {
		return fmt.Errorf("failed to request Slurm allocation: %s", out)
	}

	e.jobID, err = sbatchJobID(out)
	if err != nil {
		return fmt.Errorf("unable to identify job id")
	}
	fmt.Println(out) // Output results from sbatch for CI user.
	e.outFile = outputFile(e.jobID, e.outFile)

	return nil
}

// monitorJob examines the job's output logs and status throughout duration.
func (e *executor) monitorJob() error {
	var wg sync.WaitGroup
	wg.Add(3) // outputfile + sacct

	jobDone := make(chan bool)
	go func() {
		defer wg.Done()
		if err := batch.TailFiles([]string{e.outFile}, jobDone); err != nil {
			logger.Warn("Unable to monitor files, job output distrusted: %s", err.Error())
		}
	}()

	sig := make(chan os.Signal, 1)
	defer close(sig)
	signal.Notify(sig, syscall.SIGTERM)
	go func() {
		defer wg.Done()
		select {
		case <-sig:
			if err := cancelJob(e.sched.StopCmd, e.jobID, e.absExec.RunMech); err != nil {
				logger.Warn("Failed to cancel job (%s): %s", e.jobID, err.Error())
			}
		case <-jobDone:
			break
		}
	}()

	jobErr := make(chan error, 1)
	go func() {
		defer wg.Done()
		timeOut := time.Duration(completingTimeout)
		stdin := sacctStdin(e.sched.StateCmd, e.jobID)
		err := obtainSacct(stdin, timeOut, e.sleepTime, e.absExec.RunMech)
		jobErr <- err
	}()

	err := <-jobErr

	// Wait for configured NFS timeout window.
	batch.NFSTimeout((e.absExec.Cfg.Batch()).NFSTimeout)

	close(jobDone)
	wg.Wait()

	return err
}

// NewExecutor generates a valid Slurm executor that fullfills the executors.Executor interface.
func NewExecutor(ae *executors.AbstractExecutor) (e *executor) {
	e = &executor{
		absExec: ae,
	}

	schedOpt := ae.Cfg.Batch()

	if ae.Stage == "build_script" {
		e.sched = batch.Submission{
			StateCmd:    batch.PrefixSchedulerPath("sacct", schedOpt.SchedulerBin),
			StopCmd:     batch.PrefixSchedulerPath("scancel", schedOpt.SchedulerBin),
			IllegalArgs: []string{"-o", "--output", "-e", "--error"},
			UserArgs:    batch.IdentifyUserArgs(schedOpt.ArgumentsVariable),
		}

		e.sched.CheckIllegalArgs()
		e.sleepTime = batch.DefaultSleep
		e.outFile = fmt.Sprintf("%s/slurm-out-%%j.out", ae.Auth.ScriptDir())
		e.sched.JobArgs = fmt.Sprintf(" --output=%s %s", e.outFile, strings.Join(e.sched.UserArgs, " "))
	}

	e.sched.BatchCmd = batch.PrefixSchedulerPath("sbatch", schedOpt.SchedulerBin)

	return
}
