package cobalt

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
	sched     *batch.Submission
	outFiles  []string
	cobaltlog string
	jobID     string
	sleepTime time.Duration // Sleep between scheduler integrations.
}

func (e *executor) Prepare() error {
	if e.absExec.Cfg.Batch().SchedulerBin == "" {
		_, err := exec.LookPath("qsub")
		if err != nil {
			return fmt.Errorf("unable to locate Cobalt (%s) in the CI environment", e.sched.BatchCmd)
		}
	}

	return nil
}

func (e *executor) Run() error {
	if e.absExec.Stage != "build_script" {
		return e.absExec.RunMech.RunWithOutput("bash " + e.absExec.ScriptPath)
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
	qsubStdin := fmt.Sprintf("%s %s %s", e.sched.BatchCmd, e.sched.JobArgs, e.absExec.ScriptPath)
	out, err := e.absExec.RunMech.RunReturnOutput(qsubStdin)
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
	e.outFiles = append(e.outFiles, fmt.Sprintf("%s/%s.output", e.absExec.Auth.ScriptDir(), e.jobID))
	e.outFiles = append(e.outFiles, fmt.Sprintf("%s/%s.error", e.absExec.Auth.ScriptDir(), e.jobID))
	createFiles(e.outFiles)

	e.cobaltlog = fmt.Sprintf("%s/%s.cobaltlog", e.absExec.Auth.ScriptDir(), e.jobID)

	return nil
}

func cancelJob(cmd, jobID string, run runmechanisms.RunMechanism) error {
	out, err := run.RunReturnOutput(cmd + " " + jobID)
	if err != nil {
		return errors.New(out)
	}
	return nil
}

// monitorJob examines the job's output logs and status throughout duration.
func (e *executor) monitorJob() error {
	var wg sync.WaitGroup
	wg.Add(2) // outputfiles

	jobDone := make(chan bool, 1)
	go func() {
		defer wg.Done()
		if err := batch.TailFiles(e.outFiles, jobDone); err != nil {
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

	qstatCmd := fmt.Sprintf("%s %s", e.sched.StateCmd, e.jobID)
	for {
		_, err := e.absExec.RunMech.RunReturnOutput(qstatCmd)
		if err != nil {
			break
		}
	}

	// Wait for configured NFS timeout window.
	batch.NFSTimeout((e.absExec.Cfg.Batch()).NFSTimeout)

	close(jobDone)
	wg.Wait()

	es, err := exitStatus(e.cobaltlog)
	if err != nil {
		return fmt.Errorf("unable to identify job's final exit status: %w", err)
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
		schedOpt := (ae.Cfg.Options()).Batch

		e.sched = &batch.Submission{
			BatchCmd:    batch.PrefixSchedulerPath("qsub", schedOpt.SchedulerBin),
			StateCmd:    batch.PrefixSchedulerPath("qstat", schedOpt.SchedulerBin),
			StopCmd:     batch.PrefixSchedulerPath("qdel", schedOpt.SchedulerBin),
			IllegalArgs: []string{"-o", "--output", "-e", "--error"},
			UserArgs:    batch.IdentifyUserArgs(schedOpt.ArgumentsVariable),
		}

		e.sched.CheckIllegalArgs()
		e.sleepTime = batch.DefaultSleep
		e.sched.JobArgs = strings.Join(e.sched.UserArgs, " ")
	}

	return
}
