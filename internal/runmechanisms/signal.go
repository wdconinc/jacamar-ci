package runmechanisms

import (
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

func (a *AbstractMechanism) MonitorSignal(done chan struct{}) {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM)

	select {
	case <-sig:
		a.Mutex.Lock()
		a.TermCaptured = true
		a.Mutex.Unlock()
		return
	case <-done:
		return
	}
}

func (a *AbstractMechanism) MonitorTermination(cmd *exec.Cmd, done chan struct{}) {
	if cmd == nil {
		return
	}

	for {
		select {
		case <-done:
			return
		default:
			if a.TermCaptured {
				a.Mutex.Lock()
				a.manaageTermination(cmd.Process)
				a.Mutex.Unlock()
				return
			}
			break
		}
	}
}

func (a *AbstractMechanism) manaageTermination(proc *os.Process) {
	if proc == nil {
		return
	}

	if a.NotifyChild {
		notifyProcess(proc)
		time.Sleep(a.KillTimeout) // Wait before killing parent process.
	}
	killProcess(proc)
}

func notifyProcess(proc *os.Process) {
	if proc != nil {
		if err := proc.Signal(syscall.SIGTERM); err != nil {
			return
		}
	}
}

func killProcess(proc *os.Process) {
	if proc != nil {
		/* #nosec */
		if proc.Pid > 0 {
			_ = syscall.Kill(-proc.Pid, syscall.SIGKILL)
		} else {
			_ = proc.Kill()
		}
	}
}
