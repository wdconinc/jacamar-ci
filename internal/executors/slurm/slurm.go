package slurm

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"gitlab.com/ecp-ci/jacamar-ci/internal/batch"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logger"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
)

type executor struct {
	absExec   *executors.AbstractExecutor
	mng       batch.Manager
	id        string
	outFile   string
	sleepTime time.Duration // Sleep between scheduler interactions.
}

const (
	// completeingTimeout is the timeout enforced for jobs stuck in a COMPLETETING state.
	completingTimeout = 5 * time.Minute
)

func (e *executor) Prepare() error {
	_, err := exec.LookPath(e.mng.BatchCmd())
	if err != nil {
		return fmt.Errorf("unable to locate Slurm (%s) in the CI environment", e.mng.BatchCmd())
	}

	msg := e.mng.CheckIllegalArgs()
	if msg != "" {
		logger.Warn(msg)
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
		return fmt.Errorf("error while attempting to monitor job (%s): %w", e.id, err)
	}
	return nil
}

// submitJob schedules the job with the underlying Slurm application, capturing the JobID in the process.
func (e *executor) submitJob() error {
	sbatchStdin := fmt.Sprintf("%s --output=%s %s %s", e.mng.BatchCmd(), e.outFile, e.mng.UserArgs(), e.absExec.ScriptPath)
	out, err := e.absExec.RunMech.RunReturnOutput(sbatchStdin)
	if err != nil {
		return fmt.Errorf("failed to request Slurm allocation: %s", out)
	}

	e.id, err = sbatchJobID(out)
	if err != nil {
		return fmt.Errorf("unable to identify job id")
	}
	fmt.Println(out) // Output results from sbatch for CI user.
	e.outFile = outputFile(e.id, e.outFile)

	return nil
}

// monitorJob examines the job's output logs and status throughout duration.
func (e *executor) monitorJob() error {
	var wg sync.WaitGroup
	wg.Add(3) // outputfile + sacct

	jobDone := make(chan bool)
	go func() {
		defer wg.Done()
		// TODO (paulbry) make maxwait combination NFSTimeout + Scheduler Wait
		if err := e.mng.TailFiles([]string{e.outFile}, jobDone, 45000000000); err != nil {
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
			if err := cancelJob(e.mng.StopCmd(), e.id, e.absExec.RunMech); err != nil {
				logger.Warn("Failed to cancel job (%s): %s", e.id, err.Error())
			}
		case <-jobDone:
			break
		}
	}()

	jobErr := make(chan error, 1)
	go func() {
		defer wg.Done()
		timeOut := time.Duration(completingTimeout)
		stdin := sacctStdin(e.mng.StateCmd(), e.id)
		err := obtainSacct(stdin, timeOut, e.sleepTime, e.absExec.RunMech)
		jobErr <- err
	}()

	err := <-jobErr

	// Wait for configured NFS timeout window.
	e.mng.NFSTimeout((e.absExec.Cfg.Batch()).NFSTimeout)

	close(jobDone)
	wg.Wait()

	return err
}

// NewExecutor generates a valid Slurm executor that fullfills the executors.Executor interface.
func NewExecutor(ae *executors.AbstractExecutor) (e *executor) {
	e = &executor{
		absExec: ae,
	}

	if ae.Stage == "build_script" || ae.Stage == "prepare_exec" {
		set := batch.Settings{
			BatchCmd:    "sbatch",
			StateCmd:    "sacct",
			StopCmd:     "scancel",
			IllegalArgs: []string{"-o", "--output", "-e", "--error"},
		}
		e.mng = batch.NewBatchJob(set, ae.Cfg.Batch())

		e.sleepTime = batch.DefaultSleep
		e.outFile = fmt.Sprintf("%s/slurm-out-%%j.out", ae.Auth.ScriptDir())
	}

	return
}
