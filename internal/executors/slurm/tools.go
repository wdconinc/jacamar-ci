/*
	Add LICENSE details
*/

package slurm

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"gitlab.com/ecp-ci/hpc-executor/internal/runmechanisms"
)

// sbatchJobID parses stdout patterns from sbatch call to retrieve jobid
// returns system error if encountered
func sbatchJobID(out string) (string, error) {
	a := regexp.MustCompile(`[S-s]ubmitted\sbatch\sjob\s(\d+)`)
	matches := a.FindStringSubmatch(out)
	if len(matches) != 2 {
		return "", fmt.Errorf("unable to obtain jobID from sbatch stdout")
	}
	return matches[1], nil
}

// sacctState parses stdout from the sacct cmd to retrieve the job's state
// expected: $ sacct -n -j # --format=state
func sacctState(out string) string {
	lines := strings.Split(out, "\n")
	return strings.TrimSpace(lines[0])
}

// obtainSacct uses Slurm's sacct program to obtain the accouting information for both running
// and completed jobs.
func obtainSacct(stateCmd, jobID string, timeLimit, sleepTime time.Duration, run runmechanisms.RunMechanism) error {
	time.Sleep(sleepTime) // sleep so that Slurm assigns state and job id

	// Build a command to get exit status of the Job, executed as setuid target
	// get yesterday's date in case job started in middle of the night
	yesterday := time.Now().AddDate(0, 0, -1)
	startDate := yesterday.Format("01/02/06")
	sacctCmd := fmt.Sprintf("%s -n -j %s -L --format=state -S %s", stateCmd, jobID, startDate)
	out, err := run.RunReturnOutput(sacctCmd)

	// Wait for job to complete, then get return code
Loop:
	for {
		if err != nil || strings.TrimSpace(string(out)) == "" {
			return fmt.Errorf("unable to obtained output via sacct: %v", out)
		}

		switch jobState := sacctState(string(out)); jobState {
		case "PENDING", "RUNNING":
			out, err = run.RunReturnOutput(sacctCmd)
			time.Sleep(sleepTime)
		case "COMPLETING":
			var timeout *time.Timer
			if timeout == nil {
				timeout = time.NewTimer(timeLimit)
				defer timeout.Stop()
			}
			select {
			case <-timeout.C:
				return fmt.Errorf("slurm job %s failed, stage stuck in COMPLETING and timed out", jobID)
			default:
				out, err = run.RunReturnOutput(sacctCmd)
				time.Sleep(sleepTime)
			}
		case "COMPLETED":
			break Loop
		default: // Default will handle any other state that is considered an error.
			return fmt.Errorf("slurm job %s failed, final state %s", jobID, jobState)
		}
	}

	return nil
}

func outputFile(jobid, file string) string {
	// fix up %j's in the filenames in j.out (%% is the escape for %)
	fixupJob := regexp.MustCompile(`(^|[^%])%j`)
	out := fixupJob.ReplaceAllString(file, "${1}"+jobid)
	return out
}
