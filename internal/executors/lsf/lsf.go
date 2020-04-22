/*
	Add LICENSE details

	Package lsf ???
	TODO (paulbry) document
*/

package lsf

import (
	"fmt"
	"os/exec"
	"strings"

	"gitlab.com/ecp-ci/hpc-executor/internal/executors"
	"gitlab.com/ecp-ci/hpc-executor/internal/helpers/batch"
)

type executor struct {
	AbsExec  *executors.AbstractExecutor
	BatchSub *batch.Submission
	jobArgs  string
}

func (e *executor) Prepare() error {
	_, err := exec.LookPath(e.BatchSub.BatchCmd)
	if err != nil {
		return fmt.Errorf("unable to locate LSF (%s) in the CI environment", e.BatchSub.BatchCmd)
	}

	return nil
}

func (e *executor) Run() error {
	if e.AbsExec.Job.Stage != "build_script" {
		return e.AbsExec.RunMech.RunWithOutput("bash " + e.AbsExec.Job.ScriptPath)
	}
	e.prepJob()
	bsubStdin := fmt.Sprintf("%s -I %s", e.BatchSub.BatchCmd, e.jobArgs)

	// Wait for configured NFS timeout window.
	batch.NFSTimeout(e.AbsExec.Options.Batch.NFSTimeout)

	return e.AbsExec.RunMech.RunWithOutput(bsubStdin)
}

func (e *executor) Cleanup() error {
	return nil
}

func (e *executor) prepJob() {
	e.BatchSub.UserArgs = batch.GetUserArgs(e.AbsExec.Options.Batch.ArgumentsVariable)
	e.BatchSub.CheckIllegalArgs()
	e.jobArgs = strings.Join(e.BatchSub.UserArgs, " ")
}

type Factory struct{}

func (f *Factory) Create(absExec *executors.AbstractExecutor) (*executor, error) {
	return &executor{
		AbsExec: absExec,
		BatchSub: &batch.Submission{
			IllegalArgs: []string{"-e", "-o", "-eo", "-I"},
			BatchCmd:    batch.PrefixSchedulerPath("bsub", absExec.Options.Batch.SchedulerBin),
		},
	}, nil
}
