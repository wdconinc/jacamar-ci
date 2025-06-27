package flux

import (
	"fmt"
	"time"

	"gitlab.com/ecp-ci/jacamar-ci/internal/abstracts"
	"gitlab.com/ecp-ci/jacamar-ci/internal/augmenter"
	"gitlab.com/ecp-ci/jacamar-ci/internal/batch"
	"gitlab.com/ecp-ci/jacamar-ci/internal/execerr"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors/actions"
)

const (
	DefaultAlloc  = "flux alloc"
	DefaultCancel = "flux cancel"
	DefaultState  = "flux jobs"
)

type executor struct {
	absExec *abstracts.Executor

	mng       batch.Manager
	jobName   string
	tarAction actions.Type
	sleepTime time.Duration

	stateFile string
}

func (e *executor) Run() error {
	if !(e.absExec.Stage.StepScriptStage()) {
		err := e.absExec.Runner.JobScriptOutput(e.absExec.ScriptPath, nil)
		return execerr.ExecPotentialBuildError(e.absExec.Stage, err)
	}

	// Verify that job scripts start with a script declaration line.
	step := augmenter.OpenStepScript(e.absExec.ScriptPath)
	step.LoginShell()
	if err := step.VerifyAndWrite(); err != nil {
		return fmt.Errorf("failed to update Flux job script: %w", err)
	}

	return e.runFlux()
}

// NewExecutor generates a valid flux executor that fulfills the executors.Executor interface.
func NewExecutor(ae *abstracts.Executor) (*executor, error) {
	e := &executor{
		absExec: ae,
	}

	if e.absExec.Stage.StepScriptStage() {
		e.tarAction = actions.IdentifyAction(ae)
		e.jobName = e.tarAction.JobName(ae)
		e.sleepTime = batch.CommandDelay(ae.Cfg.Batch().CommandDelay, ae.Msg)

		e.stateFile = ae.Env.ScriptDir + "/state.out"

		set := batch.Settings{
			BatchCmd: batchCmd(e.tarAction),
			StopCmd:  DefaultCancel,
			StateCmd: DefaultState,
			IllegalArgs: []string{
				"--bg",
				"--job-name",
				"--output",
				"--error",
			},
		}

		var err error
		e.mng, err = batch.NewBatchJob(set, ae.Cfg.Batch(), ae.Msg)
		if err != nil {
			return nil, err
		}
	}

	return e, nil
}

//

func batchCmd(state actions.Type) string {
	if state == actions.ReattachAction {
		return "flux batch"
	}

	return DefaultAlloc
}
