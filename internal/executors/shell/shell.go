package shell

import (
	"errors"
	"fmt"
	"os/exec"

	"gitlab.com/ecp-ci/hpc-executor/internal/executors"
)

type executor struct {
	absExec *executors.AbstractExecutor
}

func (e *executor) Prepare() error {
	_, err := exec.LookPath("bash")
	if err != nil {
		return errors.New("unable to located Bash in the test environment")
	}

	return nil
}

func (e *executor) Run() error {
	script, err := executors.ReadJobScript(e.absExec.ScriptPath)
	if err != nil {
		return fmt.Errorf("unable to load job script: %s", err)
	}
	return e.absExec.RunMech.RunWithOutput(script)
}

func (e *executor) Cleanup() error {
	// No shell specific cleanup required.
	return nil
}

// NewExecutor generates a valid Shell executor that fullfills the executors.Executor interface.
func NewExecutor(ae *executors.AbstractExecutor) *executor {
	return &executor{
		absExec: ae,
	}
}
