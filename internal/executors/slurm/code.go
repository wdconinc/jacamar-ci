package slurm

import (
	"fmt"

	"gitlab.com/ecp-ci/jacamar-ci/internal/executors/flux"
)

type jobStateCode int

const (
	jobBootFail jobStateCode = iota
	jobCancelled
	jobCompleted
	jobDeadline
	jobFailed
	jobNodeFail
	jobOOM
	jobPending
	jobRunning
	jobRequeued
	jobResizing
	jobRevoked
	jobSuspended
	jobTimeout
	jobUnknown
)

func (j jobStateCode) String() string {
	return []string{
		"BOOT_FAIL",
		"CANCELLED",
		"COMPLETED",
		"DEADLINE",
		"FAILED",
		"NODE_FAIL",
		"OUT_OF_MEMORY",
		"PENDING",
		"RUNNING",
		"REQUEUED",
		"RESIZING",
		"REVOKED",
		"SUSPENDED",
		"TIMEOUT",
		"UNKNOWN",
	}[j]
}

func (e *executor) retrieveJobState() (jobStateCode, error) {
	out, err := e.mng.FileOutWrapper(e.absExec.Runner, e.stateFile, e.constructStateCommand())
	if err != nil {
		return jobUnknown, fmt.Errorf("unable to obtained output via sacct: %s", out)
	}

	// https://slurm.schedmd.com/sacct.html#SECTION_JOB-STATE-CODES
	return e.translateStateOutput(out), nil
}

func (e *executor) translateStateOutput(out string) jobStateCode {
	switch e.parseSacctState(out) {
	case "BOOT_FAIL", "BF":
		return jobBootFail
	case "CANCELLED", "CA":
		return jobCancelled
	case "COMPLETED", "CD":
		return jobCompleted
	case "DEADLINE", "DL":
		return jobDeadline
	case "FAILED", "F":
		return jobFailed
	case "NODEFAIL", "NF":
		return jobNodeFail
	case "OUTOFMEMORY", "OOM":
		return jobOOM
	case "PENDING", "PD":
		return jobPending
	case "RUNNING", "R":
		return jobRunning
	case "REQUEUED", "RQ":
		return jobRequeued
	case "RESIZING", "RS":
		return jobResizing
	case "REVOKED", "RV":
		return jobRevoked
	case "SUSPENDED", "S":
		return jobSuspended
	case "TIMEOUT", "TO":
		return jobTimeout
	default:
		e.mng.CommandUserWarning()
		return jobUnknown
	}
}

func translateFluxResult(r flux.JobResultCode) jobStateCode {
	switch r {
	case flux.ResultCanceled:
		return jobCancelled
	case flux.ResultCompleted:
		return jobCompleted
	case flux.ResultFailed:
		return jobFailed
	case flux.ResultTimeout:
		return jobTimeout
	default:
		return jobUnknown
	}
}
