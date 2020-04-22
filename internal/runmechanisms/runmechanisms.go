/*
	Package runmechanism ???
	TODO (paulbry) document
*/

package runmechanisms

import (
	"reflect"
	"time"

	"gitlab.com/ecp-ci/hpc-executor/internal/authuser"
)

// RunMechanism is the interface that
type RunMechanism interface {
	// RunWithOutput ???
	RunWithOutput(stdin string) error
	// RunReturnOutput ???
	RunReturnOutput(stdin string) (string, error)
	// UpdateCmdDir ???
	UpdateCmdDir(dir string)
	// AddEnvVar ???
	AddEnvVar(key, value string)
	// TransferFile ???
	TransferFile(src, dest string, validUser authuser.ValidUser) error
}

type AbstractMechanism struct {
	ManageSig   bool // Monitor and manage any incoming signal(7)
	NotifyChild bool // Notify child processes of SIGTERM prior to kill.
	KillTimeout time.Duration
}

func (a *AbstractMechanism) EnableManageSig() {
	a.ManageSig = true
}

type Factory struct{}

func (f Factory) Create() AbstractMechanism {
	// Default behaviors
	return AbstractMechanism{
		NotifyChild: true,
		KillTimeout: 20 * time.Second,
	}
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
