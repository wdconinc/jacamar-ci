package shell

import (
	"gitlab.com/ecp-ci/jacamar-ci/internal/abstracts"
	"gitlab.com/ecp-ci/jacamar-ci/internal/execerr"
)

type executor struct {
	absExec *abstracts.Executor
}

func (e *executor) Run() error {
	err := e.absExec.Runner.JobScriptOutput(e.absExec.ScriptPath, nil)
	return execerr.ExecPotentialBuildError(e.absExec.Stage, err)
}

// NewExecutor generates a valid Shell executor that fulfills the executors.Executor interface.
func NewExecutor(ae *abstracts.Executor) *executor {
	return &executor{
		absExec: ae,
	}
}
