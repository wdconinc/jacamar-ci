package runas

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

// Payload contains potential return values from the RunAs validation.
type Payload struct {
	Username    string `json:"username"`
	Sharedgroup string `json:"sharedgroup"`
}

// ValidationFactory returns the configuration appropriate function that will
// be responsible for validating the current and target service user.
func ValidationFactory() func(string, string, string) (Payload, error) {
	return validationScript
}

func validationScript(script, tarUsername, curUsername string) (Payload, error) {
	if script == "" {
		return Payload{}, errors.New("no validation script defined, please verify your configuration")
	}

	if curUsername == "" {
		return Payload{}, errors.New("unexpected system error encountered, no current user can be identified")
	}

	ok, output := invokeRunAsScript(script, tarUsername, curUsername)
	if !ok {
		return Payload{}, fmt.Errorf("runas validation failed, %s unable run on this system: %s", tarUsername, strings.TrimSuffix(string(output), "\n"))
	}

	pay, err := parseScriptStdout(output)
	if err != nil {
		return Payload{}, err
	}

	// Preform overrides if present in payload.
	if pay.Username == "" {
		if tarUsername != "" {
			pay.Username = tarUsername
		} else {
			pay.Username = curUsername
		}
	}

	return pay, nil
}

// invokeRunAsScript executes the provided script passing it the verifier and username
// as arguments ($ script verifier username), returning if true (exit status = 0)
// and  false (!=0) along with any stdout.
func invokeRunAsScript(script, verifier, username string) (bool, []byte) {
	var cmd *exec.Cmd
	if verifier != "" {
		cmd = exec.Command(script, verifier, username)
	} else {
		cmd = exec.Command(script, username)
	}

	// We want to avoid passing potential tokens to more process than necessary.
	var tarEnv []string
	for _, val := range os.Environ() {
		if !envparser.SupportedPrefix(val) {
			tarEnv = append(tarEnv, val)
		}
	}
	cmd.Env = tarEnv

	return runCommand(cmd)
}

func parseScriptStdout(output []byte) (res Payload, err error) {
	if len(output) == 0 { // No stdout, skip parsing
		return
	}

	if err := json.Unmarshal(output, &res); err != nil {
		// No JSON found in stdout, assume error
		return res, fmt.Errorf("invalid JSON returned by validate auth script, please contact your administrator")
	}
	return
}

// runCommand runs the supplied command, captures the output returning and a boolean,
// false if exit status != 0 in addition to any output ([]byte).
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
