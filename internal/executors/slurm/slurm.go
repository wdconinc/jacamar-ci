/*
	Add LICENSE details

	Package slurm ???
	TODO (paulbry) document
*/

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

	"gitlab.com/ecp-ci/hpc-executor/internal/executors"
	"gitlab.com/ecp-ci/hpc-executor/internal/helpers/batch"
	"gitlab.com/ecp-ci/hpc-executor/internal/logger"
	"gitlab.com/ecp-ci/hpc-executor/internal/runmechanisms"
)

type executor struct {
	AbsExec   *executors.AbstractExecutor
	BatchSub  *batch.Submission
	jobArgs   string
	outFile   string
	sleepTime time.Duration // Sleep between scheduler integrations.
}

func (e *executor) Prepare() error {
	_, err := exec.LookPath(e.BatchSub.BatchCmd)
	if err != nil {
		return fmt.Errorf("unable to locate Slurm (%s) in the CI environment", e.BatchSub.BatchCmd)
	}

	return nil
}

func (e *executor) Run() error {
	if e.AbsExec.Job.Stage != "build_script" {
		script, err := e.AbsExec.Job.ReadJobScript()
		if err != nil {
			return fmt.Errorf("unable to load job script: %s", err)
		}
		return e.AbsExec.RunMech.RunWithOutput(script)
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
	e.prepJob()
	if err := e.submitJob(); err != nil {
		return fmt.Errorf("error while attempting to submit job to Slurm: %w", err)
	}
	if err := e.monitorJob(); err != nil {
		return fmt.Errorf("error while attempting to monitor job (%s): %w", e.BatchSub.JobID, err)
	}
	return nil
}

func (e *executor) prepJob() {
	// Identify remaining required Slurm applications.
	e.BatchSub.StateCmd = batch.PrefixSchedulerPath("sacct", e.AbsExec.Options.Batch.SchedulerBin)
	e.BatchSub.StopCmd = batch.PrefixSchedulerPath("scancel", e.AbsExec.Options.Batch.SchedulerBin)

	e.BatchSub.UserArgs = batch.GetUserArgs(e.AbsExec.Options.Batch.ArgumentsVariable)
	e.BatchSub.CheckIllegalArgs()

	e.sleepTime = 30 * time.Second
	e.outFile = fmt.Sprintf("%s/slurm-out-%%j.out", e.AbsExec.Valid.ScriptDir)
	e.jobArgs = fmt.Sprintf(" --output=%s %s", e.outFile, strings.Join(e.BatchSub.UserArgs, " "))
}

// submitJob schedules the job with the underlying Slurm application, capturing the JobID in the process.
func (e *executor) submitJob() error {
	sbatchStdin := fmt.Sprintf("%s %s %s", e.BatchSub.BatchCmd, e.jobArgs, e.AbsExec.Job.ScriptPath)
	out, err := e.AbsExec.RunMech.RunReturnOutput(sbatchStdin)
	if err != nil {
		return fmt.Errorf("failed to request Slurm allocation: %s", out)
	}

	e.BatchSub.JobID, err = sbatchJobID(out)
	if err != nil {
		return fmt.Errorf("unable to identify job id")
	}
	fmt.Println(out) // Output results from sbatch for CI user.
	e.outFile = outputFile(e.BatchSub.JobID, e.outFile)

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
			if err := cancelJob(e.BatchSub.StopCmd, e.BatchSub.JobID, e.AbsExec.RunMech); err != nil {
				logger.Warn("Failed to cancel job (%s): %s", e.BatchSub.JobID, err.Error())
			}
		case <-jobDone:
			break
		}
	}()

	jobErr := make(chan error, 1)
	go func() {
		defer wg.Done()
		timeOut := time.Duration(5 * time.Minute) // Timeout if we're stuck in any stage.
		// TODO (paulbry) double check passing an interface to a goroutine.
		err := obtainSacct(e.BatchSub.StateCmd, e.BatchSub.JobID, timeOut, e.sleepTime, e.AbsExec.RunMech)
		jobErr <- err
	}()

	err := <-jobErr

	// Wait for configured NFS timeout window.
	batch.NFSTimeout(e.AbsExec.Options.Batch.NFSTimeout)

	close(jobDone)
	wg.Wait()

	return err
}

type Factory struct{}

func (f *Factory) Create(absExec *executors.AbstractExecutor) (*executor, error) {
	return &executor{
		AbsExec: absExec,
		BatchSub: &batch.Submission{
			IllegalArgs: []string{"-o", "--output", "-e", "--error"},
			BatchCmd:    batch.PrefixSchedulerPath("sbatch", absExec.Options.Batch.SchedulerBin),
		},
	}, nil
}
