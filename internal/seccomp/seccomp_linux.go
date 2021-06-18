// +build linux

// Package seccomp for managing Jacamar's bindings for libseccomp.
package seccomp

import (
	"syscall"

	libseccomp "github.com/seccomp/libseccomp-golang"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/errorhandling"
)

// Establish generated and enforces all rules for seccomp filters based upon the administratively
// controlled Jacamar configuration and currently identified job context.
func Establish(opt configure.Options) (err error) {
	if opt.Auth.Seccomp.Disabled {
		return
	}

	r := generate(opt)

	if len(r.calls) == 0 && r.defaultAction != blockAct {
		// No rules enforced, process can be skipped.
		return
	}

	err = r.enable()
	if err != nil {
		// Obfuscate any error identified.
		err = errorhandling.NewSeccompError(err)
	}

	return
}

// enable establishes and loads appropriate filters based upon a set of Rules.
// Errors generated during this should be observed and result in a system failure.
func (r rules) enable() error {
	filter, err := libseccomp.NewFilter(r.defaultAction)
	if err != nil {
		return err
	}

	if err = r.applyRules(filter); err != nil {
		return err
	}

	if err = filter.Load(); err != nil {
		return errorhandling.NewSeccompError(err)
	}

	return nil
}

func (r rules) applyRules(filter *libseccomp.ScmpFilter) (err error) {
	var syscallID libseccomp.ScmpSyscall

	for call, act := range r.calls {
		if act == r.defaultAction {
			// Avoid conflicting with default actions.
			continue
		}

		syscallID, err = libseccomp.GetSyscallFromName(call)
		if err == nil {
			err = filter.AddRule(syscallID, act)
		}
		if err != nil {
			return
		}
	}

	err = r.setuidRules(filter)

	return
}

func (r rules) setuidRules(filter *libseccomp.ScmpFilter) error {
	if !r.setuid || (r.defaultAction == blockAct && r.calls["ioctl"] != allowAct) {
		// Avoid rule based upon admin defined criteria or identified allowed actions.
		// At this time we only manage a single system call based upon these rules.
		return nil
	}

	call, err := libseccomp.GetSyscallFromName("ioctl")
	if err != nil {
		return err
	}

	cond, err := libseccomp.MakeCondition(1, libseccomp.CompareEqual, syscall.TIOCSTI)
	if err != nil {
		return err
	}

	return filter.AddRuleConditional(call, blockAct, []libseccomp.ScmpCondition{cond})
}
