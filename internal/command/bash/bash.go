package bash

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

const (
	defaultShell = "/usr/bin/bash"
)

type shell struct {
	abs            *command.AbstractCommander
	cmd            *exec.Cmd
	etcProfileOnly bool
	noBashProfile  bool
	pty            bool
}

func (s *shell) PipeOutput(stdin string) error {
	if s.cmd == nil {
		return errors.New("command (exec.Cmd) not found, verify properly built")
	}

	cmd := &exec.Cmd{}
	s.abs.CloneCmd(s.cmd, cmd)

	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = io.MultiWriter(os.Stdout, &stdoutBuf)
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderrBuf)
	s.prepStdin(stdin, cmd)

	return s.abs.RunCmd(cmd)
}

func (s *shell) ReturnOutput(stdin string) (string, error) {
	if s.cmd == nil {
		return "", errors.New("command (exec.Cmd) not found, verify properly built")
	}

	cmd := &exec.Cmd{}
	s.abs.CloneCmd(s.cmd, cmd)

	var b bytes.Buffer
	cmd.Stdout = &b
	cmd.Stderr = &b
	s.prepStdin(stdin, cmd)

	err := s.abs.RunCmd(cmd)

	var sb strings.Builder
	sb.Write(b.Bytes())

	return sb.String(), err
}

func (s *shell) prepStdin(stdin string, cmd *exec.Cmd) {
	var sb strings.Builder
	if s.etcProfileOnly {
		sb.WriteString("source /etc/profile\n")
	}
	sb.WriteString(stdin)

	if s.pty {
		cmd.Args = append(cmd.Args, sb.String())
	} else {
		cmd.Stdin = bytes.NewBufferString(sb.String())
	}
}

func (s *shell) CommandDir(dir string) {
	s.cmd.Dir = dir
}

func (s *shell) RequestContext() context.Context {
	return s.abs.SignalContext()
}

func (s *shell) SigtermReceived() bool {
	return s.abs.SigtermReceived()
}

func (s *shell) AppendEnv(e []string) {
	s.cmd.Env = append(s.cmd.Env, e...)
}

func (s *shell) build(name string, arg ...string) {
	/* #nosec */
	// launching subprocess with variables required
	cmd := exec.Command(name, arg...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	s.cmd = cmd
}

// Factory is used to defined requirements and interface to all related methods.
type Factory struct {
	AbsCmdr *command.AbstractCommander
}

// CreateStdShell generates a shell that is targeted at authorization level command execution.
// Upon successful creation a command ($ bash) will be defined for future runs, via
// stdin. No setuid (or similar) mechanism are enabled and the current environment is
// replicated in the command. It is expected that this is used as part of a Jacamar-Auth
// application with no downscoping specified.
func (f Factory) CreateStdShell(cfg configure.Configurer) (*shell, error) {
	if f.AbsCmdr == nil {
		return nil, errors.New(
			"AbstractCommander structure is nil, verify factory for CreateStdShell",
		)
	}

	s := &shell{
		abs: f.AbsCmdr,
		cmd: nil,
	}

	s.build(identifyShell(cfg.General()))
	s.cmd.Env = os.Environ()

	return s, nil
}

// CreateBaseShell generates a shell that is targeted at job level command/script execution.
// Upon successful creation a command ($ env -i HOME=? bash ?) will be defined for future
// runs, via stdin. Runs are always presented with a completely clean bash login shell.
// It is expected that this is invoked as part of the Jacamar application.
func (f Factory) CreateBaseShell(au authuser.Authorized, cfg configure.Configurer) (*shell, error) {
	if f.AbsCmdr == nil {
		return nil, errors.New(
			"AbstractCommander structure is nil, verify factory for CreateBaseShell",
		)
	}

	s := &shell{
		abs:            f.AbsCmdr,
		cmd:            nil,
		etcProfileOnly: envparser.EtcProfileOnly(),
		noBashProfile:  envparser.NoBashProfile(),
	}

	// Override and enforce default behaviors.
	s.abs.KillTimeout = 0 * time.Second

	arg := []string{"-i", fmt.Sprintf("HOME=%s", au.HomeDir()), identifyShell(cfg.General())}

	if s.etcProfileOnly || s.noBashProfile {
		arg = append(arg, "--noprofile")
	} else { // Default login shell.
		arg = append(arg, "--login")
	}

	s.build("/usr/bin/env", arg...)

	return s, nil
}

// CreateSetuidShell generates a setuid enabled shell targeting the authorized user.
// Upon successful creation a command ($ bash) will be defined for future
// runs, via stdin. Runs are always presented with a controlled command environment. Only
// custom executor defined variables (e.g. CUSTOM_ENV_) will be replicated. It is
// expected that this is used as part of a Jacamar-Auth application when downscoping is specified.
func (f Factory) CreateSetuidShell(
	au authuser.Authorized,
	cfg configure.Configurer,
	state envparser.StatefulEnv,
) (*shell, error) {
	if f.AbsCmdr == nil {
		return nil, errors.New(
			"AbstractCommander structure is nil, verify factory for CreateSetuidShell",
		)
	}

	s := &shell{
		abs: f.AbsCmdr,
		cmd: nil,
	}

	// This lookup is occurring as privileged user (root) in their environment.
	s.build(identifyShell(cfg.General()))

	// Calling targetValidUser will ensure the safeEnv is established for command.
	if err := s.targetValidUser(au, cfg.Auth().Broker.URL != "", state); err != nil {
		return nil, fmt.Errorf("unable to generate setuid command: %w", err)
	}
	s.CommandDir(au.HomeDir())

	return s, nil
}

// CreateSudoShell  generates a shell targeting the authorized user with downscoping via
// sudo su.  All future commands will be executed within the users pseudo-terminal and the
// environment for them is dictated by Jacamar's. It is expected that this is used only
// as part of a Jacamar-Auth application when downscoping is specified.
func (f Factory) CreateSudoShell(
	au authuser.Authorized,
	cfg configure.Configurer,
	state envparser.StatefulEnv,
) (*shell, error) {
	if f.AbsCmdr == nil {
		return nil, errors.New(
			"AbstractCommander structure is nil, verify factory for CreateSudoShell",
		)
	}

	s := &shell{
		abs: f.AbsCmdr,
		cmd: nil,
		pty: true,
	}

	// Build Sudo Su command with specific behaviors based upon manuals:
	// sudo(8): https://man7.org/linux/man-pages/man8/sudo.8.html
	// -E (preserve-env): Keep custom executor established environment
	// su(1): https://man7.org/linux/man-pages/man1/su.1.html
	// {username}: Target for downscope based upon authorization
	// -m (preserve-environment): Keep custom executor established environment
	// -s (shell): Target shell based upon configuration or default
	// --pty: Create a pseudo-terminal for the session
	// -c: Pass a command into the sessions, specific command set during execution
	s.build(
		"sudo",
		"-E",
		"su",
		au.Username(),
		"-m",
		"-s",
		identifyShell(cfg.General()),
		"--pty",
		"-c",
	)
	s.cmd.Env = safeEnv(au, cfg.Auth().Broker.URL != "", state.BrokerToken)
	s.CommandDir(au.HomeDir())

	return s, nil
}

func identifyShell(gen configure.General) string {
	if gen.Shell != "" {
		return gen.Shell
	}

	path, err := exec.LookPath("bash")
	if err != nil || path == "" {
		// This should be exceedingly rare as Bash is a requirement for deployment
		// but revert to default in case encountered.
		path = defaultShell
	}
	return path
}
