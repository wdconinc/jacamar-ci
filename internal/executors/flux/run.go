package flux

import (
	"fmt"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/batch"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors/actions"
)

func (e *executor) runFlux() error {
	switch e.tarAction {
	case actions.DefaultAction:
		return e.defaultRun()
	case actions.AllocateAction:
		return e.allocateRun()
	case actions.DetachAction:
		return e.detachRun()
	case actions.CancelAction:
		return e.cancelRun()
	case actions.ReattachAction:
		return e.reattachRun()
	default:
		return fmt.Errorf("action %s not supported for Flux", e.tarAction.String())
	}
}

func (e *executor) defaultRun() error {
	_ = e.submitAndMonitor(e.constructAllocCommand(), "")

	// In the case of job submission there is value in verifying the
	// details of the resulting job completion/failure status separably
	// from relying on the exit of our "flux alloc" command.
	return e.verifyJobResults()
}

func (e *executor) allocateRun() error {
	if err := e.absExec.Runner.PipeOutput(e.constructAllocCommand()); err != nil {
		e.absExec.Msg.Error("Failed to allocate compute resources")
		return err
	}

	if err := e.waitForRunning(); err != nil {
		return err
	}

	e.absExec.Msg.Notify("Allocation completed, job name: %s", e.jobName)
	e.mng.NoScriptMsg()

	return nil
}

func (e *executor) cancelRun() error {
	e.absExec.Msg.Notify("Canceling Flux job %s...", e.jobName)
	e.mng.NoScriptMsg()

	out, err := e.absExec.Runner.ReturnOutput(fmt.Sprintf(
		"%s %s",
		e.mng.StopCmd(),
		e.constructStopArg(),
	))
	if err != nil {
		e.absExec.Msg.Error(out)
	} else {
		e.absExec.Msg.Notify(out)
	}

	return err
}

func (e *executor) detachRun() error {
	if err := e.absExec.Runner.JobScriptOutput(
		e.absExec.ScriptPath,
		e.constructAllocCommand(),
	); err != nil {
		return err
	}

	if err := e.waitForRunning(); err != nil {
		return err
	}

	e.absExec.Msg.Notify("Job submission detached, job name: %s", e.jobName)

	return nil
}

func (e *executor) reattachRun() error {
	jd, err := RetrieveJobDetails(e.absExec, e.mng, e.jobName, e.mng.StateCmd(), e.stateFile)
	if err != nil {
		return err
	}

	return e.submitAndMonitor(e.constructBatchCommand(jd))
}

//

func (e *executor) constructAllocCommand() string {
	cmd := []string{
		fmt.Sprintf("--job-name=%s", e.jobName),
		e.mng.UserArgs(),
	}

	if e.tarAction == actions.DetachAction || e.tarAction == actions.AllocateAction {
		cmd = append(cmd, "--bg")
	}

	cmdStr := e.mng.BatchCmd(strings.Join(cmd, " "))
	e.absExec.Msg.Notify("Flux job command: %s %s", cmdStr, e.absExec.ScriptPath)

	return cmdStr
}

func (e *executor) constructBatchCommand(jd JobDetails) (string, string) {
	fluxBinary := batch.PrefixSchedulerPath("flux", e.absExec.Cfg.Batch().SchedulerBin)
	cmd := []string{
		"-o output.stdout.type=kvs",
		e.mng.UserArgs(),
	}

	cmdStr := fmt.Sprintf(
		"%s proxy %s flux watch $(%s proxy %s %s",
		fluxBinary,
		jd.URI,
		fluxBinary,
		jd.URI,
		e.mng.BatchCmd(strings.Join(cmd, " ")),
	)
	cmdSuffix := ")"

	e.absExec.Msg.Notify("Flux batch command: %s %s%s", cmdStr, e.absExec.ScriptPath, cmdSuffix)

	return cmdStr, cmdSuffix
}
