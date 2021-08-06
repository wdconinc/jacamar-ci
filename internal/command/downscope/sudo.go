package downscope

import (
	"fmt"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

// CreateSudoShell  generates a shell targeting the authorized user with downscoping via
// sudo su.  All future commands will be executed within the users pseudo-terminal and the
// environment for them is dictated by Jacamar's. It is expected that this is used only
// as part of downscoping.
func (f Factory) CreateSudoShell(state envparser.StatefulEnv) *shell {
	// Build Sudo command with specific behaviors based upon manuals:
	// sudo(8): https://man7.org/linux/man-pages/man8/sudo.8.html
	// -E (preserve-env): Keep custom executor established environment
	// {username}: Target for downscope based upon authorization
	// -s (shell): Target shell based upon configuration or default
	args := append([]string{"-E"}, sudoArguments(f.Cfg.General(), f.AuthUser.CIUser().Username)...)

	f.SysLog.Info("sudo command target account: ", f.AuthUser.CIUser().Username)

	return f.buildSudo(state, "sudo", args)
}

func (f Factory) buildSudo(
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
	arg = append(arg, []string{command.IdentifyShell(f.Cfg.General()),
		"-c",
		jCmd}...)

	s.build(name, arg...)
	s.cmd.Env = safeEnv(f.AuthUser, f.Cfg.Auth(), state.BrokerToken)
	s.CommandDir(f.identifyWorkDir())

	f.SysLog.Debug("downscope command generated: ", strings.Join(s.cmd.Args, " "))

	return s
}

func sudoArguments(gen configure.General, username string) []string {
	return []string{
		"-u",
		username,
		"--",
	}
}
