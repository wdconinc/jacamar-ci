/*
	Add LICENSE details

	Package cobalt ???
	TODO (paulbry) document
*/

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

	"gitlab.com/ecp-ci/hpc-executor/internal/executors"
	"gitlab.com/ecp-ci/hpc-executor/internal/helpers/batch"
	"gitlab.com/ecp-ci/hpc-executor/internal/logger"
	"gitlab.com/ecp-ci/hpc-executor/internal/runmechanisms"
)

type executor struct {
	AbsExec   *executors.AbstractExecutor
	BatchSub  *batch.Submission
	jobArgs   string
	outFiles  []string
	cobaltlog string
	sleepTime time.Duration // Sleep between scheduler integrations.
}

func (e *executor) Prepare() error {
	_, err := exec.LookPath(e.BatchSub.BatchCmd)
	if err != nil {
		return fmt.Errorf("unable to locate Cobalt (%s) in the CI environment", e.BatchSub.BatchCmd)
	}

	return nil
}

func (e *executor) Run() error {
	if e.AbsExec.Job.Stage != "build_script" {
		return e.AbsExec.RunMech.RunWithOutput("bash " + e.AbsExec.Job.ScriptPath)
	}
	return e.runCobalt()
}

func (e *executor) Cleanup() error {
	// No cobalt specific cleanup required.
	return nil
}

func (e *executor) runCobalt() error {
	e.prepJob()
	if err := e.submitJob(); err != nil {
		return fmt.Errorf("error while attempting to submit job to Cobalt: %w", err)
	}
	if err := e.monitorJob(); err != nil {
		return fmt.Errorf("error while attempting to monitor job (%s): %w", e.BatchSub.JobID, err)
	}
	return nil
}

func (e *executor) prepJob() {
	e.BatchSub.StateCmd = batch.PrefixSchedulerPath("qstat", e.AbsExec.Options.Batch.SchedulerBin)
	e.BatchSub.StopCmd = batch.PrefixSchedulerPath("qdel", e.AbsExec.Options.Batch.SchedulerBin)

	e.BatchSub.UserArgs = batch.GetUserArgs(e.AbsExec.Options.Batch.ArgumentsVariable)
	e.BatchSub.CheckIllegalArgs()
	e.sleepTime = 30 * time.Second
	e.jobArgs = strings.Join(e.BatchSub.UserArgs, " ")
}

func (e *executor) submitJob() error {
	qsubStdin := fmt.Sprintf("%s %s %s", e.BatchSub.BatchCmd, e.jobArgs, e.AbsExec.Job.ScriptPath)
	out, err := e.AbsExec.RunMech.RunReturnOutput(qsubStdin)
	if err != nil {
		return fmt.Errorf("failed to request Cobalt allocation: %s", out)
	}

	jobid, err := qsubJobID(out)
	if err != nil {
		return fmt.Errorf("failed to identify jobid from qsub stdout: %s", out)
	}
	e.BatchSub.JobID = jobid
	fmt.Printf("Submitted batch job %s\n", e.BatchSub.JobID)

	// generate expected output/error files
	e.outFiles = append(e.outFiles, fmt.Sprintf("%s/%s.output", e.AbsExec.Valid.ScriptDir, e.BatchSub.JobID))
	e.outFiles = append(e.outFiles, fmt.Sprintf("%s/%s.error", e.AbsExec.Valid.ScriptDir, e.BatchSub.JobID))
	createFiles(e.outFiles)

	e.cobaltlog = fmt.Sprintf("%s/%s.cobaltlog", e.AbsExec.Valid.ScriptDir, e.BatchSub.JobID)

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
			if err := cancelJob(e.BatchSub.StopCmd, e.BatchSub.JobID, e.AbsExec.RunMech); err != nil {
				logger.Warn("Failed to cancel job (%s): %s", e.BatchSub.JobID, err.Error())
			}
		case <-jobDone:
			break
		}
	}()

	qstatCmd := fmt.Sprintf("%s %s", e.BatchSub.StateCmd, e.BatchSub.JobID)
	for {
		_, err := e.AbsExec.RunMech.RunReturnOutput(qstatCmd)
		if err != nil {
			break
		}
	}

	// Wait for configured NFS timeout window.
	batch.NFSTimeout(e.AbsExec.Options.Batch.NFSTimeout)

	close(jobDone)
	wg.Wait()

	es, err := exitStatus(e.cobaltlog)
	if err != nil {
		return fmt.Errorf("unable to identify job's final exit status: %w", err)
	}
	fmt.Println(es)

	return nil
}

type Factory struct{}

func (f *Factory) Create(absExec *executors.AbstractExecutor) (*executor, error) {
	return &executor{
		AbsExec: absExec,
		BatchSub: &batch.Submission{
			IllegalArgs: []string{"-o", "--output", "-e", "--error"},
			BatchCmd:    batch.PrefixSchedulerPath("qsub", absExec.Options.Batch.SchedulerBin),
		},
	}, nil
}
