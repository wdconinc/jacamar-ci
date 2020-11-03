package command

import (
	"os/exec"
	"reflect"
	"sync"
	"time"
)

const (
	killDuration = 20 // Default duration.
)

// Commander interface provides the lowest level mechanisms that are supported by
// Jacamar for influencing how commands/stdin is executed on the underlying or target
// system. Idly it should be interacted with via a Runner interface built on top of.
type Commander interface {
	// WithOutput executes the provided stdin. All output from the command is piped
	// directly to stdout/stderr. Bypasses the runner command and instead rely solely
	// on the its underlying base/environment layer to avoid execution on such resources.
	PipeOutput(stdin string) error
	// ReturnOutput executes the provided stdin. All output from the command is returned
	// as a string. Bypasses the runner command and instead rely solely on the its
	// underlying base/environment layer to avoid execution on such resources.
	ReturnOutput(stdin string) (string, error)
	// CommandDir changes the directory where command will be executed.
	CommandDir(dir string)
	// SigtermReceived returns a boolean based upon if a SIGTERM has been captured.
	SigtermReceived() bool
	// AppendEnv appends the provided slice to the command's environment.
	AppendEnv([]string)
}

// AbstractCommander organizes configurations for all Runner interface. Each can
// implement support for configuration in their own way with no strict enforcement
// on how they are observed.
type AbstractCommander struct {
	Mutex        sync.Mutex
	KillTimeout  time.Duration
	ManageSig    bool // Monitor and manage any incoming signal(7)
	NotifyTerm   bool // Send SIGTERM to sub-processes
	TermCaptured bool
}

// EnableNotifyTerm safely enables the use of SIGKILL.
func (a *AbstractCommander) EnableNotifyTerm() {
	a.Mutex.Lock()
	a.NotifyTerm = true
	a.Mutex.Unlock()
}

// CloneCmd clones all values from the source exec.Cmd struct to the
// provided destination.
func CloneCmd(src, dest *exec.Cmd) {
	if src == nil || dest == nil {
		// Lets avoid a panic.
		return
	}
	val := reflect.ValueOf(src)
	if val.Kind() == reflect.Ptr {
		ex := val.Elem()
		y := reflect.New(ex.Type())
		ey := y.Elem()
		ey.Set(ex)
		reflect.ValueOf(dest).Elem().Set(y.Elem())
	}
}

// NewAbsCmdr generate a valid AbstractCommander structure with application defaults
// establish signal (SIGTERM) monitoring.
func NewAbsCmdr(done chan struct{}) *AbstractCommander {
	a := &AbstractCommander{
		ManageSig:    true,
		NotifyTerm:   false,
		KillTimeout:  killDuration * time.Second,
		TermCaptured: false,
	}

	go a.MonitorSignal(done)

	return a
}
