package pbs

import (
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"gitlab.com/ecp-ci/jacamar-ci/internal/augmenter"
	"gitlab.com/ecp-ci/jacamar-ci/internal/batch"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors"
)

type executor struct {
	absExec *executors.AbstractExecutor
	mng     batch.Manager

	outFile string
	jobName string
}

func (e *executor) Run() error {
	if !(e.absExec.Stage == "step_script" || e.absExec.Stage == "build_script") {
		return e.absExec.Runner.JobScriptOutput(e.absExec.ScriptPath)
	}

	e.absExec.Msg.Notify("The PBS executor for Jacamar CI is currently under active developments, changes will occur.")

	// Job scripts to be submitted via sbatch, needs to be updated.
	step := augmenter.OpenStepScript(e.absExec.ScriptPath)
	step.LoginShell()
	if err := step.VerifyAndWrite(); err != nil {
		return fmt.Errorf("failed to updated PBS job script: %w", err)
	}

	return e.runPBS()
}

func (e *executor) runPBS() error {
	// Pre-create output file to avoid issues with jobs stuck in queue.
	batch.CreateFiles([]string{e.outFile}, e.absExec.Msg)

	var wg sync.WaitGroup
	wg.Add(1)

	cmdErr := make(chan error, 1)
	defer close(cmdErr)
	go func() {
		defer wg.Done()
		// qsub will cancel the job when sigterm is received
		e.submitJob(cmdErr)
	}()

	err := <-cmdErr
	wg.Wait()

	return err
}

func (e *executor) submitJob(cmdErr chan error) {
	qsubStdin := e.mng.BatchCmd(fmt.Sprintf(
		"-Wblock=true -j eo -o %s -N %s %s",
		e.outFile,
		e.jobName,
		e.mng.UserArgs(),
	))

	err := e.absExec.Runner.JobScriptOutput(e.absExec.ScriptPath, qsubStdin)
	cmdErr <- err
}

// NewExecutor generates a valid PBS executor that fulfills the executors.Executor interface.
func NewExecutor(ae *executors.AbstractExecutor) (*executor, error) {
	var err error
	e := &executor{
		absExec: ae,
	}

	if e.absExec.Stage == "step_script" || ae.Stage == "build_script" {
		set := batch.Settings{
			BatchCmd:    "qsub",
			IllegalArgs: []string{"-o", "-e", "-j", "-z", "-Wblock", "-N"},
		}

		e.jobName = fmt.Sprintf(
			"ci-%s_%d",
			ae.Env.RequiredEnv.JobID,
			time.Now().Unix(),
		)

		e.mng, err = batch.NewBatchJob(set, ae.Cfg.Batch(), ae.Msg)
		if err != nil {
			return nil, err
		}

		e.outFile = filepath.Clean(fmt.Sprintf(
			"%s/pbs-ci-%s.out",
			ae.Auth.CIUser().ScriptDir,
			ae.Env.RequiredEnv.JobID,
		))
	}

	return e, nil
}
