package runmechanisms

import (
	"os"
	"os/exec"
	"os/signal"
	"reflect"
	"syscall"
	"time"
)

func CloneValues(src interface{}, dest interface{}) {
	val := reflect.ValueOf(src)
	if val.Kind() == reflect.Ptr {
		starX := val.Elem()
		y := reflect.New(starX.Type())
		starY := y.Elem()
		starY.Set(starX)
		reflect.ValueOf(dest).Elem().Set(y.Elem())
	} else {
		dest = val.Interface()
	}
}

/*
	TODO (paulbry) document shared functionality
*/
func (a AbstractMechanism) MonitorSignal(cmd *exec.Cmd, done chan bool) {
	if cmd == nil {
		return
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM)

	go func() {
		select {
		case <-sig:
			a.manaageTermination(cmd.Process)
		case <-done:
			break
		}
	}()
}

func (a AbstractMechanism) manaageTermination(proc *os.Process) {
	if proc == nil {
		return
	}

	if a.NotifyChild {
		notifyProcess(proc)
	}
	time.Sleep(a.KillTimeout) // Wait before killing parent process.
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
