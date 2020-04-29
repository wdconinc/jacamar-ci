package lsf

import (
	"fmt"
	"os/exec"
	"strings"

	"gitlab.com/ecp-ci/hpc-executor/internal/batch"
	"gitlab.com/ecp-ci/hpc-executor/internal/executors"
)

type executor struct {
	absExec *executors.AbstractExecutor
	sched   batch.Submission
}

func (e *executor) Prepare() error {
	_, err := exec.LookPath(e.sched.BatchCmd)
	if err != nil {
		return fmt.Errorf("unable to locate LSF (%s) in the CI environment", e.sched.BatchCmd)
	}

	return nil
}

func (e *executor) Run() error {
	if e.absExec.Stage != "build_script" {
		return e.absExec.RunMech.RunWithOutput("bash " + e.absExec.ScriptPath)
	}
	bsubStdin := fmt.Sprintf("%s -I %s", e.sched.BatchCmd, e.sched.JobArgs)

	// Wait for configured NFS timeout window.
	batch.NFSTimeout((e.absExec.Cfg.Batch()).NFSTimeout)

	return e.absExec.RunMech.RunWithOutput(bsubStdin)
}

func (e *executor) Cleanup() error {
	return nil
}

// NewExecutor generates a valid LSF executor that fullfills the executors.Executor interface.
func NewExecutor(ae *executors.AbstractExecutor) (e *executor) {
	e = &executor{
		absExec: ae,
	}

	batchOpt := ae.Cfg.Batch()
	if ae.Stage == "build_script" {
		e.sched = batch.Submission{
			IllegalArgs: []string{"-e", "-o", "-eo", "-I"},
			UserArgs:    batch.IdentifyUserArgs(batchOpt.ArgumentsVariable),
		}
		e.sched.CheckIllegalArgs()
		e.sched.JobArgs = strings.Join(e.sched.UserArgs, " ")
	}
	e.sched.BatchCmd = batch.PrefixSchedulerPath("bsub", batchOpt.SchedulerBin)

	return
}
