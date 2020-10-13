package federation

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

const (
	authEnv = "GITLAB_AUTH_TOKEN"
)

// Payload contains potential return values from the Federation validation.
type Payload struct {
	Username string `json:"username"`
}

// ValidationFactory returns the configuration appropriate function that will
// be responsible for validating the authorization token and federated user.
func ValidationFactory() func(string, string, string) (Payload, error) {
	return validationScript
}

func validationScript(script, authToken, fedUsername string) (Payload, error) {
	if fedUsername == "" {
		return Payload{}, fmt.Errorf("no federated username provided, please verify your social sign and IdP")
	}

	// No validation script provided, use IDP provided username.
	if script == "" {
		return Payload{
			Username: fedUsername,
		}, nil
	}

	ok, output := invokeFederationScript(script, authToken, fedUsername)
	if !ok {
		return Payload{}, fmt.Errorf("federation validation failed, %s unable run on this system: %s", fedUsername, strings.TrimSuffix(string(output), "\n"))
	}

	pay, err := parseScriptStdout(output)
	if err != nil {
		return Payload{}, err
	}

	// Perform overrides if present in payload.
	if pay.Username == "" {
		pay.Username = fedUsername
	}

	return pay, nil
}

// invokeFederationScript executes the provided script passing it the federated username
// as an argument ($ script username), and the verify as an environment variables
// GITLAB_AUTH_TOKEN,  returning if true (exit status = 0 and  false (!=0) along with any stdout.
func invokeFederationScript(script, verifier, username string) (bool, []byte) {
	cmd := exec.Command(script, username)

	// We want to avoid passing potential tokens to more process than necessary.
	var tarEnv []string
	for _, val := range os.Environ() {
		if !envparser.SupportedPrefix(val) {
			tarEnv = append(tarEnv, val)
		}
	}
	tarEnv = append(tarEnv, fmt.Sprintf("%s=%s", authEnv, verifier))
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
