//go:build linux
// +build linux

package seccomp

import (
	"syscall"

	libseccomp "github.com/seccomp/libseccomp-golang"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
)

var (
	allowAct libseccomp.ScmpAction
	blockAct libseccomp.ScmpAction
)

func init() {
	allowAct = libseccomp.ActAllow
	blockAct = libseccomp.ActErrno.SetReturnCode(int16(syscall.EPERM))
}

type rules struct {
	setuid        bool
	defaultAction libseccomp.ScmpAction
	calls         map[string]libseccomp.ScmpAction
}

func generate(opt configure.Options) (r rules) {
	if opt.Auth.Seccomp.BlockAll {
		r.defaultAction = blockAct
	} else {
		r.defaultAction = allowAct
	}

	r.calls = make(map[string]libseccomp.ScmpAction)
	if !opt.Auth.Seccomp.BlockAll {
		updateCalls(&r, blockAct, opt.Auth.Seccomp.BlockCalls)
	}
	updateCalls(&r, allowAct, opt.Auth.Seccomp.AllowCalls)

	// default rules
	setuid(&r, opt)

	return
}

func updateCalls(r *rules, action libseccomp.ScmpAction, list []string) {
	for _, e := range list {
		r.calls[e] = action
	}
}

func setuid(r *rules, opt configure.Options) {
	r.setuid = opt.Auth.Downscope == "setuid"
}
