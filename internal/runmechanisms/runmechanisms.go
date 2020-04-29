package runmechanisms

import (
	"time"

	"gitlab.com/ecp-ci/hpc-executor/internal/authuser"
)

const (
	// TODO (paulbry) This should be configurable.
	killDuration = 20 // Default duration.
)

// RunMechanism implements a supported interface with a goal of allowing commands to be executed by an underlying
// mechanism that remains consistant across command execution.
type RunMechanism interface {
	// RunWithOutput executes the provided stdin. All output from the command is piped directly to stdin/stdout.
	RunWithOutput(stdin string) error
	// RunReturnOutput executes the provided stdin. All output from the command is returned as a string.
	RunReturnOutput(stdin string) (string, error)
	// UpdateCmdDir changes the directory where command will be executed.
	UpdateCmdDir(dir string)
	// TransferFile using the underlying mechanism, transfer a file to a new destination owned by the target
	// authorized user.
	TransferFile(src, dest string, au authuser.Authorized) error
}

// AbstractMechanism organizes configurations for all implement RunMechanism. Each can implement support
// for configuration in their own way with no strict enforcement on how they are observed.
type AbstractMechanism struct {
	ManageSig   bool // Monitor and manage any incoming signal(7)
	NotifyChild bool // Notify child processes of SIGTERM prior to kill.
	KillTimeout time.Duration
}

// EnableManageSig enables signal management, indicating the target RunMechanism
// should handle incoming SIGTERM, killing the processes after a timeout duration.
func (a *AbstractMechanism) EnableManageSig() {
	a.ManageSig = true
}

// NewAbsMech generate a valid AbstractMechanism structure with application defaults.
func NewAbsMech() AbstractMechanism {
	return AbstractMechanism{
		ManageSig:   false,
		NotifyChild: true,
		KillTimeout: killDuration * time.Second,
	}
}
