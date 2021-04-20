package bash

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
)

type shell struct {
	Mutex sync.Mutex
	abs   *command.AbstractCommander
	cmd   *exec.Cmd
}

func (s *shell) PipeOutput(stdin string) error {
	cmd := &exec.Cmd{}

	s.Mutex.Lock()
	s.abs.CloneCmd(s.cmd, cmd)
	s.Mutex.Unlock()

	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = io.MultiWriter(os.Stdout, &stdoutBuf)
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderrBuf)
	cmd.Stdin = bytes.NewBufferString(stdin)

	return s.abs.RunCmd(cmd)
}

func (s *shell) ReturnOutput(stdin string) (string, error) {
	cmd := &exec.Cmd{}

	s.Mutex.Lock()
	s.abs.CloneCmd(s.cmd, cmd)
	s.Mutex.Unlock()

	var b bytes.Buffer
	cmd.Stdout = &b
	cmd.Stderr = &b
	cmd.Stdin = bytes.NewBufferString(stdin)

	err := s.abs.RunCmd(cmd)

	var sb strings.Builder
	sb.Write(b.Bytes())

	return sb.String(), err
}

func (s *shell) CommandDir(dir string) {
	s.Mutex.Lock()
	s.cmd.Dir = dir
	s.Mutex.Unlock()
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

func (s *shell) CopiedCmd() *exec.Cmd {
	cmd := &exec.Cmd{}

	s.Mutex.Lock()
	s.abs.CloneCmd(s.cmd, cmd)
	s.Mutex.Unlock()

	return cmd
}

func (s *shell) ModifyCmd(name string, arg ...string) {
	s.Mutex.Lock()
	s.cmd.Path = name
	s.cmd.Args = append([]string{name}, arg...)
	if filepath.Base(name) == name {
		if lp, err := exec.LookPath(name); err == nil {
			s.cmd.Path = lp
		}
	}
	s.Mutex.Unlock()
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
	Cfg     configure.Configurer
}

// CreateBaseShell generates a shell that is targeted at job level command/script execution.
// Upon successful creation a command ($ env -i HOME=? bash ?) will be defined for future
// runs, via stdin. Runs are always presented with a completely clean bash login shell.
// It is expected that this is invoked as part of the Jacamar application.
func (f Factory) CreateBaseShell(au authuser.Authorized) *shell {
	s := &shell{
		abs: f.AbsCmdr,
		cmd: nil,
	}

	// Override and enforce default behaviors.
	s.abs.KillTimeout = 0 * time.Second

	s.build(
		"/usr/bin/env",
		"-i",
		fmt.Sprintf("HOME=%s", au.HomeDir()),
		command.IdentifyShell(f.Cfg.General()),
		"--login",
	)

	return s
}
