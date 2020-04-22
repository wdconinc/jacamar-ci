package authuser

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"syscall"
)

// validateRunAs manages RunAs validation logic and will return the admin validated username
// or an error if the job should be halted.
func (v *ValidUser) validateRunAs(gitlabUser, runasTarget, script, jobid string) (string, error) {
	if script == "" {
		return "", fmt.Errorf("no SetUIDValidateRunAs script defined, please contact you administrator")
	}

	ok, output := invokeRunAsScript(script, runasTarget, gitlabUser, jobid)
	if !ok {
		return "", fmt.Errorf("runas validation failed, %s unable run on this system", gitlabUser)
	}

	pay, err := parseRunAsStdout(output)
	if err != nil {
		return "", err
	}

	// Preform overrides if present in payload.
	if pay.Username != "" {
		runasTarget = pay.Username
	}
	if pay.Sharedgroup != "" {
		v.SharedGroup = pay.Sharedgroup
	}

	// If a runasTarget is not defined yet the gitlabUser has been
	// validated by the script it will be returned.
	if runasTarget == "" {
		return gitlabUser, nil
	}
	return runasTarget, nil
}

// invokeRunAsScript executes the provided script passing it the verifier and username
// as arguments ($ script verifier username), returning if true (exit status = 0)
// and  false (!=0) along with any stdout.
func invokeRunAsScript(script, verifier, username, jobid string) (bool, []byte) {
	var cmd *exec.Cmd

	if verifier != "" {
		cmd = exec.Command(script, verifier, username)
	} else {
		cmd = exec.Command(script, username)
	}
	cmd.Env = append(cmd.Env, fmt.Sprintf("CI_JOB_ID=%v", jobid))
	return runCommand(cmd)
}

type runasPayload struct {
	Username    string `json:"username"`
	Sharedgroup string `json:"sharedgroup"`
}

func parseRunAsStdout(output []byte) (runasPayload, error) {
	res := runasPayload{}
	if len(output) == 0 { // No stdout, skip parsing
		return res, nil
	}

	err := json.Unmarshal(output, &res)
	if err != nil { // No JSON found in stdout, assume error
		return res, fmt.Errorf("invalid JSON returned by validate auth script, please contact your administrator")
	}
	return res, nil
}

// runCommand runs the supplied command, captures the output returning and a boolean,
// false if exit status != 0 in addition to any output ([]byte)
func runCommand(cmd *exec.Cmd) (bool, []byte) {
	if cmd == nil {
		return false, []byte{}
	}

	ret, err := cmd.Output()
	if err != nil {
		if exiterr, ok := err.(*exec.ExitError); ok {
			if _, ok := exiterr.Sys().(syscall.WaitStatus); ok {
				return false, ret
			}
		}
		return false, []byte{}
	}
	return true, ret
}
