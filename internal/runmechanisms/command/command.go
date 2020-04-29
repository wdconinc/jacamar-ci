package command

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"syscall"
	"time"

	"gitlab.com/ecp-ci/hpc-executor/internal/authuser"
	"gitlab.com/ecp-ci/hpc-executor/internal/runmechanisms"
)

type mechanism struct {
	abs runmechanisms.AbstractMechanism
	cmd *exec.Cmd
}

func (m *mechanism) RunWithOutput(stdin string) error {
	if m.cmd == nil {
		return fmt.Errorf("command not found unable to execute %s, verify command is properly built", stdin)
	}

	var cmd *exec.Cmd = &exec.Cmd{}
	runmechanisms.CloneValues(m.cmd, cmd)

	done := make(chan bool)
	defer close(done)
	go m.abs.MonitorSignal(cmd, done)

	cmd.Stdin = bytes.NewBufferString(stdin)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func (m *mechanism) RunReturnOutput(stdin string) (string, error) {
	if m.cmd == nil {
		return "", fmt.Errorf("command not found unable to execute %s, verify command is properly built before invoking", stdin)
	}

	var cmd *exec.Cmd = &exec.Cmd{}
	runmechanisms.CloneValues(m.cmd, cmd)

	if m.abs.ManageSig {
		done := make(chan bool)
		defer close(done)
		go m.abs.MonitorSignal(cmd, done)
	}

	cmd.Stdin = bytes.NewBufferString(stdin)
	out, err := cmd.CombinedOutput()

	return string(out), err
}

func (m *mechanism) UpdateCmdDir(dir string) {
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
		return err
	}

	return nil
}

func (m *mechanism) build(name string, arg ...string) {
	cmd := exec.Command(name, arg...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	m.cmd = cmd
}

// Factory is used to defined requirements and interface to all related methods.
type Factory struct {
	AbsMech runmechanisms.AbstractMechanism
}

// CreateStd generates a base run mechanism that is targed at authorization level command execution.
// Upon successful creation a command ($ bash) will be defined for future run, via stdin. No setuid
// (or similar) mechanism are enabled and the current environment is replicated in the command.
func (f Factory) CreateStd() (m *mechanism) {
	m = &mechanism{
		abs: f.AbsMech,
		cmd: nil,
	}

	m.build("bash")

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

	m.build("env", "-i", fmt.Sprintf("HOME=%s", au.HomeDir()), "bash", "--login")

	return
}

// CreateSudo ???
// TODO (paulbry) implement and document
func (f Factory) CreateSudo(au authuser.Authorized) (*mechanism, error) {
	return nil, fmt.Errorf("support for sudo run_mechanism not implemented at this time")
}

// CreateSetuid generates a setuid focused run mechanism targeting the authorized user.
// Upon successful creation a command ($ bash --login) will be defined for future
// runs, via stdin. Runs are always presented with a controlled command environment. Only
// custom executor defined variables (e.g. CUSTOM_ENV_) will be replicated.
func (f Factory) CreateSetuid(au authuser.Authorized) (m *mechanism, err error) {
	m = &mechanism{
		abs: f.AbsMech,
		cmd: nil,
	}

	m.build("bash", "--login")
	m.UpdateCmdDir(au.HomeDir())
	if err := m.targetValidUser(au); err != nil {
		return nil, fmt.Errorf("unable to generate setuid command: %w", err)
	}

	return
}
