package overrides

import (
	"fmt"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
)

type ssh struct {
	serverURL string
	stage     glstages.Stage
	sshTar    string
}

func sshInit(c cfg, i []Overrider) []Overrider {
	sshTar, found := sshTarGet()
	if found {
		return append(i, ssh{
			serverURL: c.env.ServerURL,
			stage:     c.stage,
			sshTar:    sshTar,
		})
	}

	return i
}

func (s ssh) ScriptPreAppend() []string {
	if !s.stage.GetSourcesStage() {
		return []string{}
	}

	projDir, found := projDirGet()
	if found {
		return []string{
			fmt.Sprintf(
				"git config -f '%s/.git/config' url.\"%s\".insteadOf %s &> /dev/null || true",
				projDir,
				s.sshTar,
				s.serverURL,
			),
		}
	}

	return []string{}
}

func (ssh) ModifyEval(eval string) string {
	return eval
}

func (s ssh) PreRunExec() {
	if s.stage.GetSourcesStage() {
		msg := logging.NewMessenger()
		msg.Notify("Using Git SSH feature, targeting %s", s.sshTar)
	}
}

func (ssh) JobCleanup() {
	// No action required.
}

//

func sshTarGet() (string, bool) {
	if envparser.TrueEnvUserVar(envkeys.FFGitSSHOverride) {
		host, hostFound, hostErr := envparser.GetUserVar(envkeys.CISSHHost, "hostname")
		port, portFound, portErr := envparser.GetUserVar(envkeys.CISSHPort, "number,max=5")

		if (hostFound && hostErr == nil) && (portFound && portErr == nil) {
			if port == "22" {
				port = ""
			}

			return fmt.Sprintf("git@%s:%s", host, port), true
		}

		return "", false
	}

	sshTar, found, err := envparser.GetUserVar(envkeys.FFGitSSHOverride, "unix_addr,max=100,min=5")
	if found && err == nil {
		if !strings.Contains(sshTar, "@") {
			return "git@" + sshTar, found
		}

		return sshTar, found
	}

	return "", false
}
