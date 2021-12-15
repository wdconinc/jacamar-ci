package command

import (
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/sirupsen/logrus"
)

// MonitorSignal continuously monitors for SIGTERM until either it is
// encountered of the channel closed.
func (a *AbstractCommander) MonitorSignal() {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM)

	<-sig

	a.TermCaptured = true
	a.cancelCtx()
}

// MonitorTermination associates a command with the process of awaiting an identified
// termination signal. If encountered the commanded with be properly terminated.
func (a *AbstractCommander) MonitorTermination(cmd *exec.Cmd, cmdErr chan error) {
	if cmd == nil {
		return
	}

	select {
	case <-cmdErr:
		// command stopped/failed so monitoring no longer required
		return
	case <-a.sigCtx.Done():
		a.manageTermination(cmd.Process)
	}
}

func (a *AbstractCommander) manageTermination(proc *os.Process) {
	if proc == nil {
		return
	}

	a.sysLog.Info("SIGTERM captured, initiating job termination")

	if a.NotifyTerm {
		notifyProcess(proc, a.sysLog)
		time.Sleep(a.KillTimeout) // Wait before killing process.
	}
	killProcess(proc, a.sysLog)
}

func notifyProcess(proc *os.Process, sysLog *logrus.Entry) {
	if proc != nil {
		sysLog.Debugf("notifying process of SIGTERM: %d", proc.Pid)

		if err := proc.Signal(syscall.SIGTERM); err != nil {
			return
		}
	}
}

func killProcess(proc *os.Process, sysLog *logrus.Entry) {
	if proc != nil {
		var err error

		sysLog.Debugf("stopping process: %d", proc.Pid)

		if proc.Pid > 0 {
			err = syscall.Kill(-proc.Pid, syscall.SIGKILL)
		} else {
			err = proc.Kill()
		}

		if err != nil {
			sysLog.Errorf("failed to terminate process %d: %v", proc.Pid, err)
		}
	}
}
