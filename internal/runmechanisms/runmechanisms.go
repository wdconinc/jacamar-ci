package runmechanisms

import (
	"reflect"
	"sync"
	"time"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
)

const (
	// DefaultRunner is the default run mechanism that should be used.
	DefaultRunner = "standard"
	killDuration  = 20 // Default duration.
)

// Runner implements a supported interface with a goal of allowing commands to be executed by an underlying
// layer remaining consistent across job execution.
type Runner interface {
	// JobScriptOutput interacts the underlying mechanism to execute the (GitLab generated) script, integrating
	// the executor specified stdin. The expected script (file path) is provided and the runner will
	// ensure that both the target execution layer as well as admin defined run_mechanism are observed.
	// 	<Runner defined base/environment> $ <stdin> <runner command (optional)> <script>
	// It is not true in all cases that the runner will interject specific commands that relate
	// to script execution. All output from the job script's execution will be piped to stdout/stderr.
	JobScriptOutput(script string, stdin ...interface{}) error
	// JobScriptReturns functions almost identical to JobScriptOutput but returning stdout/stderr as a string.
	JobScriptReturn(script string, stdin ...interface{}) (string, error)
	// WithOutput executes the provided stdin. All output from the command is piped directly to stdout/stderr.
	// Bypasses the runner command and instead rely solely on the its underlying base/environment
	// layer to avoid execution on such resources.
	PipeOutput(stdin string) error
	// ReturnOutput executes the provided stdin. All output from the command is returned as a string.
	// Bypasses the runner command and instead rely solely on the its underlying base/environment
	// layer to avoid execution on such resources.
	ReturnOutput(stdin string) (string, error)
	// CommandDir changes the directory where command will be executed.
	CommandDir(dir string)
	// TransferFile using the underlying mechanism, transfer a file to a new destination owned by the target
	// authorized user.
	TransferFile(src, dest string, au authuser.Authorized, msg logging.Messenger) error
	// SigtermReceived returns a boolean based upon if a SIGTERM has been captured.
	SigtermReceived() bool
}

// AbstractMechanism organizes configurations for all Runner interface. Each can implement support
// for configuration in their own way with no strict enforcement on how they are observed.
type AbstractMechanism struct {
	Mutex        sync.Mutex
	KillTimeout  time.Duration
	ManageSig    bool // Monitor and manage any incoming signal(7)
	NotifyChild  bool // Notify child processes of SIGTERM prior to kill.
	TermCaptured bool
}

func (a *AbstractMechanism) EnableNotifyChild() {
	a.Mutex.Lock()
	a.NotifyChild = true
	a.Mutex.Unlock()
}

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

// NewAbsMech generate a valid AbstractMechanism structure with application defaults.
func NewAbsMech(done chan struct{}) *AbstractMechanism {
	a := &AbstractMechanism{
		ManageSig:    true,
		NotifyChild:  false,
		KillTimeout:  killDuration * time.Second,
		TermCaptured: false,
	}

	go a.MonitorSignal(done)

	return a
}
