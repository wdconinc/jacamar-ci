package bash

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
)

type shell struct {
	abs *command.AbstractCommander
	cmd *exec.Cmd
}

func (s *shell) PipeOutput(stdin string) error {
	if s.cmd == nil {
		return errors.New("command (exec.Cmd) not found, verify properly built")
	}

	s.abs.Mutex.Lock()
	var cmd *exec.Cmd = &exec.Cmd{}
	command.CloneCmd(s.cmd, cmd)

	if s.abs.ManageSig {
		done := make(chan struct{})
		defer close(done)
		go s.abs.MonitorTermination(cmd, done)
	}

	cmd.Stdin = bytes.NewBufferString(stdin)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	s.abs.Mutex.Unlock()

	return cmd.Run()
}

func (s *shell) ReturnOutput(stdin string) (string, error) {
	if s.cmd == nil {
		return "", errors.New("command (exec.Cmd) not found, verify properly built")
	}

	s.abs.Mutex.Lock()
	var cmd *exec.Cmd = &exec.Cmd{}
	command.CloneCmd(s.cmd, cmd)

	if s.abs.ManageSig {
		done := make(chan struct{})
		defer close(done)
		go s.abs.MonitorTermination(cmd, done)
	}
	cmd.Stdin = bytes.NewBufferString(stdin)
	s.abs.Mutex.Unlock()

	out, err := cmd.CombinedOutput()

	return string(out), err
}

func (s *shell) CommandDir(dir string) {
	s.cmd.Dir = dir
}

func (s *shell) SigtermReceived() bool {
	return s.abs.TermCaptured
}

func (s *shell) build(name string, arg ...string) {
	cmd := exec.Command(name, arg...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	s.cmd = cmd
}

// Factory is used to defined requirements and interface to all related methods.
type Factory struct {
	AbsCmdr *command.AbstractCommander
}

// CreateStd generates a shell that is targed at authorization level command execution.
// Upon successful creation a command ($ bash) will be defined for future runs, via
// stdin. No setuid (or similar) mechanism are enabled and the current environment is
// replicated in the command.
func (f Factory) CreateStdShell() (*shell, error) {
	if f.AbsCmdr == nil {
		return nil, errors.New("AbstractCommander structure is nil, verify factory for CreateStdShell")
	}

	s := &shell{
		abs: f.AbsCmdr,
		cmd: nil,
	}

	s.build("bash")

	return s, nil
}

// CreateBase generates a shell that is targed at job level command/script execution.
// Upon successful creation a command ($ env -i HOME=? bash --login) will be defined for future
// runs, via stdin. Runs are always presented with a completely clean bash login shell.
func (f Factory) CreateBaseShell(au authuser.Authorized) (*shell, error) {
	if f.AbsCmdr == nil {
		return nil, errors.New("AbstractCommander structure is nil, verify factory for CreateBaseShell")
	}

	s := &shell{
		abs: f.AbsCmdr,
		cmd: nil,
	}

	// Override and enforce default behaviors.
	s.abs.KillTimeout = 0 * time.Second
	s.abs.NotifyChild = false

	s.build("env", "-i", fmt.Sprintf("HOME=%s", au.HomeDir()), "bash", "--login")

	return s, nil
}

// CreateSetuid generates a setuid enabled shell targeting the authorized user.
// Upon successful creation a command ($ bash) will be defined for future
// runs, via stdin. Runs are always presented with a controlled command environment. Only
// custom executor defined variables (e.g. CUSTOM_ENV_) will be replicated.
func (f Factory) CreateSetuidShell(au authuser.Authorized) (*shell, error) {
	if f.AbsCmdr == nil {
		return nil, errors.New("AbstractCommander structure is nil, verify factory for CreateSetuidShell")
	}

	s := &shell{
		abs: f.AbsCmdr,
		cmd: nil,
	}

	// This lookup is occuring as privileged user (root) in their environment.
	s.build("bash")
	if err := s.targetValidUser(au); err != nil {
		return nil, fmt.Errorf("unable to generate setuid command: %w", err)
	}
	s.CommandDir(au.HomeDir())

	return s, nil
}
