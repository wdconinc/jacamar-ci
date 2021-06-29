package shell

import (
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors"
)

type executor struct {
	absExec *executors.AbstractExecutor
}

func (e *executor) Run() error {
	return e.absExec.Runner.JobScriptOutput(e.absExec.ScriptPath)
}

// NewExecutor generates a valid Shell executor that fulfills the executors.Executor interface.
func NewExecutor(ae *executors.AbstractExecutor) *executor {
	return &executor{
		absExec: ae,
	}
}
