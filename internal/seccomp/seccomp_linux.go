// +build linux

// Package seccomp for managing Jacamar's bindings for libseccomp.
package seccomp

import (
	"syscall"

	libseccomp "github.com/seccomp/libseccomp-golang"

	"gitlab.com/ecp-ci/jacamar-ci/internal/errorhandling"
)

// Enable establishes and loads appropriate filters based upon a set of Rules.
// Errors generated during this should be observed and result in a system failure.
func (r Rules) Enable() error {
	if r.disabled || len(r.blocked) == 0 {
		return nil
	}

	filter, err := libseccomp.NewFilter(libseccomp.ActAllow)
	if err != nil {
		return errorhandling.NewSeccompError(err)
	}

	if err = r.block(filter); err != nil {
		return errorhandling.NewSeccompError(err)
	}

	if err = filter.Load(); err != nil {
		return errorhandling.NewSeccompError(err)
	}

	return nil
}

func (r Rules) block(filter *libseccomp.ScmpFilter) (err error) {
	var syscallID libseccomp.ScmpSyscall

	for _, element := range r.blocked {
		syscallID, err = libseccomp.GetSyscallFromName(element)
		if err == nil {
			err = filter.AddRule(syscallID, libseccomp.ActErrno.SetReturnCode(int16(syscall.EPERM)))
		}
		if err != nil {
			return err
		}
	}

	return err
}
