/*
	Add LICENSE details

	Package shell implements the GitLab shell executor (Bash only) closely mirroring the original's
	functionality. However, all aspects of the
	TODO (paulbry) document
*/

package shell

import (
	"errors"
	"fmt"
	"os/exec"

	"gitlab.com/ecp-ci/hpc-executor/internal/executors"
)

type executor struct {
	AbsExec *executors.AbstractExecutor
}

func (e *executor) Prepare() error {
	_, err := exec.LookPath("bash")
	if err != nil {
		return errors.New("unable to located Bash in the test environment")
	}

	return nil
}

func (e *executor) Run() error {
	script, err := e.AbsExec.Job.ReadJobScript()
	if err != nil {
		return fmt.Errorf("unable to load job script: %s", err)
	}
	return e.AbsExec.RunMech.RunWithOutput(script)
}

func (e *executor) Cleanup() error {
	// No shell specific cleanup required.
	return nil
}

type Factory struct{}

func (f *Factory) Create(absExec *executors.AbstractExecutor) (*executor, error) {
	return &executor{
		AbsExec: absExec,
	}, nil
}
