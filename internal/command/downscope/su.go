package downscope

import (
	"fmt"
	"os/exec"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

// CreateSuShell  generates a shell targeting the authorized user with downscoping via
// su. This shares the same functionality as 'CreateSudoShell' only with the use
// of the sudo application.
func (f Factory) CreateSuShell(state envparser.StatefulEnv) *shell {
	f.SysLog.Info("su command target account: ", f.AuthUser.CIUser().Username)

	return f.buildSu(state, "su", suArguments(f.Cfg.General(), f.AuthUser.CIUser().Username))
}

func (f Factory) buildSu(
	state envparser.StatefulEnv,
	name string,
	arg []string,
) *shell {
	s := &shell{
		abs: f.AbsCmdr,
		cmd: nil,
		pty: true,
	}

	jName, jArgs := command.JacamarCmd(f.Cfg.Auth(), f.Concrete)
	jCmd := fmt.Sprintf("%s %s", jName, strings.Join(jArgs, " "))
	arg = append(arg, jCmd)

	s.build(name, arg...)
	s.cmd.Env = safeEnv(f.AuthUser, f.Cfg.Auth(), state.BrokerToken)
	s.CommandDir(f.identifyWorkDir())

	f.SysLog.Debug("downscope command generated: ", strings.Join(s.cmd.Args, " "))

	return s
}

func suArguments(gen configure.General, username string) []string {
	argumentList := []string{
		username,
		"-m",
		"-s",
		command.IdentifyShell(gen),
	}
	// CENTOS doesn't have the PTY flag for the su command.
	// Proactively check for it before appending it to the list.

	if cmd, _ := exec.Command("su", "--help").Output(); strings.Contains(string(cmd), "--pty") {
		argumentList = append(argumentList, "--pty")
	}
	argumentList = append(argumentList, "-c")
	return argumentList
}
