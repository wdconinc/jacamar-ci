package flux

import (
	"encoding/json"
	"fmt"
	"strings"
)

type allJobs struct {
	Jobs []jobDetails `json:"jobs"`
}

type jobDetails struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Result     string `json:"result"`
	State      string `json:"state"`
	Success    bool   `json:"success"`
	ReturnCode int    `json:"returncode"`
}

func (e *executor) retrieveJobDetails() (jobDetails, error) {
	out, err := e.absExec.Runner.FileOutput(e.stateFile, e.constructJobCommand())
	if err != nil {
		return jobDetails{}, fmt.Errorf("unable to obtain job details: %s", out)
	}

	// Attempt to cleanup output to prevent cases where unexpected login/logout
	// scripts exist. We cannot account for all potential cases and will continue
	// to advise users to be aware of these edge cases.
	cleanOut := strings.TrimLeftFunc(out, func(r rune) bool {
		return r != '{'
	})
	cleanOut = strings.TrimRightFunc(cleanOut, func(r rune) bool {
		return r != '}'
	})

	jobs := allJobs{}

	if err = json.Unmarshal([]byte(cleanOut), &jobs); err != nil {
		return jobDetails{}, fmt.Errorf("unable to parse jobs output: %s", out)
	}

	if len(jobs.Jobs) == 0 {
		return jobDetails{}, fmt.Errorf("no job found for %s", e.jobName)
	} else if len(jobs.Jobs) > 1 {
		return jobDetails{}, fmt.Errorf("multiple jobs found with identical names %s", e.jobName)
	}

	return jobs.Jobs[0], nil
}

func (e *executor) constructJobCommand() string {
	return fmt.Sprintf(
		"%s --user=%s --name=%s -a --json",
		e.mng.StateCmd(),
		e.absExec.Env.Username,
		e.jobName,
	)
}

//

type jobResultCode int

const (
	resultCompleted jobResultCode = iota
	resultFailed
	resultCanceled
	resultTimeout
	resultNone
)

func (j jobResultCode) String() string {
	return []string{
		"COMPLETED",
		"FAILED",
		"CANCELED",
		"TIMEOUT",
		"NONE",
	}[j]
}

func (j jobDetails) parseResult() jobResultCode {
	// https://flux-framework.readthedocs.io/projects/flux-core/en/latest/man1/flux-jobs.html#job-status
	switch j.Result {
	case "COMPLETED", "CD":
		return resultCompleted
	case "FAILED", "F":
		return resultFailed
	case "CANCELED", "CA":
		return resultCanceled
	case "TIMEOUT", "TO":
		return resultTimeout
	default:
		return resultNone
	}
}
