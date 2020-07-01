package slurm

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"gitlab.com/ecp-ci/jacamar-ci/internal/logger"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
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

func outputFile(jobid, file string) string {
	// fix up %j's in the filenames in j.out (%% is the escape for %)
	fixupJob := regexp.MustCompile(`(^|[^%])%j`)
	out := fixupJob.ReplaceAllString(file, "${1}"+jobid)
	return out
}

func sacctStdin(stateCmd, jobID string) string {
	yesterday := time.Now().AddDate(0, 0, -1)
	startDate := yesterday.Format("01/02/06")
	return fmt.Sprintf("%s -n -j %s -L --format=state -S %s", stateCmd, jobID, startDate)
}

// sacctState parses stdout from the sacct cmd to retrieve the job's state.
func sacctState(out string) string {
	lines := strings.Split(out, "\n")
	return strings.TrimSpace(lines[0])
}

// obtainSacct uses Slurm's sacct program to obtain the accouting information for both running
// and completed jobs. The expected stdin will invoke t
func obtainSacct(stdin string, timeLimit, sleepTime time.Duration, run runmechanisms.Runner) error {
	var completing *time.Timer

	time.Sleep(sleepTime) // sleep so that Slurm assigns state and job id
	out, err := run.ReturnOutput(stdin)
Loop:
	for {
		if err != nil || strings.TrimSpace(string(out)) == "" {
			return fmt.Errorf("unable to obtained output via sacct: %v", out)
		}

		switch jobState := sacctState(string(out)); jobState {
		case "PENDING", "RUNNING":
			out, err = run.ReturnOutput(stdin)
			time.Sleep(sleepTime)
		case "COMPLETING":
			if completing == nil {
				completing = time.NewTimer(timeLimit)
				defer completing.Stop()
			}
			select {
			case <-completing.C:
				return errors.New("slurm job failed, stage stuck in COMPLETING and timed out")
			default:
				out, err = run.ReturnOutput(stdin)
				time.Sleep(sleepTime)
			}
		case "COMPLETED":
			break Loop
		default: // Default will handle any other state that is considered an error.
			return fmt.Errorf("slurm job failed, final state %s", jobState)
		}
	}

	return nil
}

func monitorTermination(done chan struct{}, run runmechanisms.Runner, stopCmd, id string) {
	for {
		select {
		case <-done:
			return
		default:
			if run.SigtermReceived() {
				if err := cancelJob(stopCmd, id, run); err != nil {
					logger.Warn("Failed to cancel job (%s) %s", id, err.Error())
				}
				return
			}
		}
	}
}
