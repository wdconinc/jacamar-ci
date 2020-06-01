package bash

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"strings"
	"syscall"
	"time"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logger"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
)

type mechanism struct {
	abs *runmechanisms.AbstractMechanism
	cmd *exec.Cmd
}

func (m *mechanism) JobScriptOutput(script string, stdin ...interface{}) error {
	if m.abs.TermCaptured {
		return errors.New("sigterm captured, job cancled before execution")
	}

	return m.PipeOutput(strings.TrimSpace(fmt.Sprint(stdin...) + " " + script))
}

func (m *mechanism) JobScriptReturn(script string, stdin ...interface{}) (string, error) {
	if m.abs.TermCaptured {
		return "", errors.New("sigterm captured, job cancled before execution")
	}

	return m.ReturnOutput(strings.TrimSpace(fmt.Sprint(stdin...) + " " + script))
}

func (m *mechanism) PipeOutput(stdin string) error {
	if m.cmd == nil {
		return errors.New("command (exec.Cmd) not found, verify command is properly built")
	}

	m.abs.Mutex.Lock()
	var cmd *exec.Cmd = &exec.Cmd{}
	runmechanisms.CloneValues(m.cmd, cmd)

	if m.abs.ManageSig {
		done := make(chan struct{})
		defer close(done)
		go m.abs.MonitorTermination(cmd, done)
	}

	cmd.Stdin = bytes.NewBufferString(stdin)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	m.abs.Mutex.Unlock()

	return cmd.Run()
}

func (m *mechanism) ReturnOutput(stdin string) (string, error) {
	if m.cmd == nil {
		return "", errors.New("command (exec.Cmd) not found, verify command is properly built")
	}

	m.abs.Mutex.Lock()
	var cmd *exec.Cmd = &exec.Cmd{}
	runmechanisms.CloneValues(m.cmd, cmd)

	if m.abs.ManageSig {
		done := make(chan struct{})
		defer close(done)
		go m.abs.MonitorTermination(cmd, done)
	}
	cmd.Stdin = bytes.NewBufferString(stdin)
	m.abs.Mutex.Unlock()

	out, err := cmd.CombinedOutput()

	return string(out), err
}

func (m *mechanism) CommandDir(dir string) {
	m.cmd.Dir = dir
}

func (m *mechanism) TransferFile(src, dest string, auth authuser.Authorized) error {
	usr, err := user.Current()
	if err != nil {
		return err
	}

	if usr.Uid == "0" {
		if err := changeOwner(src, auth); err != nil {
			return err
		}
	}

	if err := os.Rename(src, dest); err != nil {
		logger.Warn("Error during file transfer: %s", err.Error())
		return err
	}

	return nil
}

func (m *mechanism) SigtermReceived() bool {
	return m.abs.TermCaptured
}

func (m *mechanism) build(name string, arg ...string) {
	cmd := exec.Command(name, arg...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	m.cmd = cmd
}

// Factory is used to defined requirements and interface to all related methods.
type Factory struct {
	AbsMech *runmechanisms.AbstractMechanism
}

// CreateStd generates a base run mechanism that is targed at authorization level command execution.
// Upon successful creation a command ($ bash) will be defined for future run, via stdin. No setuid
// (or similar) mechanism are enabled and the current environment is replicated in the command.
func (f Factory) CreateStd() (m *mechanism) {
	m = &mechanism{
		abs: f.AbsMech,
		cmd: nil,
	}

	m.build("/bin/bash")

	return
}

// CreateBase generates a base run mechanism that is targed at job level command/script execution.
// Upon successful creation a command ($ env -i HOME=? bash --login) will be defined for future
// runs, via stdin. Runs are always presented with a completely clean bash login shell.
func (f Factory) CreateBase(au authuser.Authorized) (m *mechanism) {
	m = &mechanism{
		abs: f.AbsMech,
		cmd: nil,
	}

	// Override and enforce default behaviors.
	m.abs.KillTimeout = 0 * time.Second
	m.abs.NotifyChild = false

	m.build("env", "-i", fmt.Sprintf("HOME=%s", au.HomeDir()), "/bin/bash", "--login")

	return
}

// CreateSudo ???
// TODO (paulbry) implement and document
func (f Factory) CreateSudo(au authuser.Authorized) (*mechanism, error) {
	return nil, fmt.Errorf("support for sudo run_mechanism not implemented at this time")
}

// CreateSetuid generates a setuid focused run mechanism targeting the authorized user.
// Upon successful creation a command ($ bash) will be defined for future
// runs, via stdin. Runs are always presented with a controlled command environment. Only
// custom executor defined variables (e.g. CUSTOM_ENV_) will be replicated.
func (f Factory) CreateSetuid(au authuser.Authorized) (m *mechanism, err error) {
	m = &mechanism{
		abs: f.AbsMech,
		cmd: nil,
	}

	m.build("/bin/bash")
	m.CommandDir(au.HomeDir())
	if err := m.targetValidUser(au); err != nil {
		return nil, fmt.Errorf("unable to generate setuid command: %w", err)
	}

	return
}
