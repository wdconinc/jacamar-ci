package ulimit

import (
	"syscall"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
)

// UserManage enforces ulimit modification/management within userspace.
// This should be invoked in the `jacamar` application.
func UserManage(gen configure.General, msg logging.Messenger) {
	if gen.DisableLimitMods {
		return
	}

	if err := setStack(); err != nil {
		// Failure to get/set the stack_size may not adversely affect a job,
		// providing users with a warning should be more than sufficient.
		msg.Warn("Unable to set RLIMIT_STACK: %s", err.Error())
	}
}

func setStack() (err error) {
	rl := syscall.Rlimit{}
	if err = syscall.Getrlimit(syscall.RLIMIT_STACK, &rl); err != nil {
		return
	}

	if rl.Cur < rl.Max {
		rl.Cur = rl.Max
		err = syscall.Setrlimit(syscall.RLIMIT_STACK, &rl)
	}

	return
}
