package downscope

import (
	"bytes"
	"context"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"

	"github.com/sirupsen/logrus"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
)

type shell struct {
	abs   *command.AbstractCommander
	sig   command.Signaler
	cmd   *exec.Cmd
	pty   bool
	mutex sync.Mutex
}

func (s *shell) PipeOutput(stdin string) error {
	cmd := s.CopiedCmd()

	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = io.MultiWriter(os.Stdout, &stdoutBuf)
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderrBuf)
	if stdin != "" {
		s.prepStdin(stdin, cmd)
	}

	return s.abs.RunCmd(cmd, s.sig)
}

func (s *shell) ReturnOutput(stdin string) (string, error) {
	cmd := s.CopiedCmd()

	var b bytes.Buffer
	cmd.Stdout = &b
	cmd.Stderr = &b
	if stdin != "" {
		s.prepStdin(stdin, cmd)
	}

	err := s.abs.RunCmd(cmd, s.sig)

	var sb strings.Builder
	sb.Write(b.Bytes())

	return sb.String(), err
}

func (s *shell) CommandDir(dir string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.cmd.Dir = dir
}

func (s *shell) RequestContext() context.Context {
	return s.abs.SignalContext()
}

func (s *shell) SigtermReceived() bool {
	return s.abs.SigtermReceived()
}

func (s *shell) AppendEnv(e []string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.cmd.Env = append(s.cmd.Env, e...)
}

func (s *shell) CopiedCmd() *exec.Cmd {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	cmd := &exec.Cmd{}
	s.abs.CloneCmd(s.cmd, cmd)

	return cmd
}

func (s *shell) ModifyCmd(name string, arg ...string) {
	log.Println("ModifyCmd not supported for Downscoping")
}

func (s *shell) build(name string, arg ...string) {
	/* #nosec */
	// launching subprocess with variables required
	cmd := exec.Command(name, arg...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	s.cmd = cmd
}

func (s *shell) prepStdin(stdin string, cmd *exec.Cmd) {
	var sb strings.Builder
	sb.WriteString(stdin)

	if s.pty {
		cmd.Args = append(cmd.Args, sb.String())
	} else {
		cmd.Stdin = bytes.NewBufferString(sb.String())
	}
}

func (f Factory) identifyWorkDir() string {
	tar := f.Cfg.Auth().DownscopeCmdDir
	if tar != "" {
		return filepath.Clean(tar)
	}

	// JacamarCmd will always return a path in this workflow.
	path, _ := command.JacamarCmd(f.Cfg.Auth(), f.Concrete)
	return filepath.Dir(path)
}

// Factory is used to defined requirements and interface to all related methods.
type Factory struct {
	AbsCmdr  *command.AbstractCommander
	SysLog   *logrus.Entry
	Cfg      configure.Configurer
	AuthUser authuser.Authorized
	Concrete arguments.ConcreteArgs
}

// CreateStdShell generates a shell that is targeted at authorization level command execution.
// Upon successful creation a command ($ bash) will be defined for future runs, via
// stdin. No setuid (or similar) mechanism are enabled and the current environment is
// replicated in the command. It is expected that this is used as part of a Jacamar-Auth
// application with no downscoping specified.
func (f Factory) CreateStdShell() *shell {
	s := &shell{
		abs: f.AbsCmdr,
		sig: command.SystemSignals{},
		cmd: nil,
	}

	name, args := command.JacamarCmd(f.Cfg.Auth(), f.Concrete)
	s.build(name, args...)
	s.cmd.Env = os.Environ()
	s.CommandDir(f.identifyWorkDir())

	return s
}
