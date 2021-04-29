package seccomp

import (
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
)

type Rules struct {
	disabled bool
	blocked  []string
}

// Establish create rules for establishment of seccomp filters based upon the administratively
// controlled Jacamar configuration.
func Establish(c arguments.ConcreteArgs, cfg configure.Configurer) (r Rules) {
	auth := cfg.Auth()

	if auth.Seccomp.Disabled {
		r.disabled = true
		return
	}

	setuid(&r, c, cfg)

	r.blocked = removeDuplicate(append(r.blocked, auth.Seccomp.BlockCalls...))

	return
}

func setuid(r *Rules, c arguments.ConcreteArgs, cfg configure.Configurer) {
	if cfg.Auth().Downscope == "setuid" && !cobaltSetuidException(c, cfg) {
		r.blocked = append(r.blocked, "ioctl")
	}
}

// cobaltSetuidException implement a cobalt only exception for ioctl to be observed in a limited
// fashion only when the job script is known to be submitted to the scheduler.
func cobaltSetuidException(c arguments.ConcreteArgs, cfg configure.Configurer) bool {
	tar := strings.TrimSpace(strings.ToLower(cfg.General().Executor))
	if tar != "cobalt" && tar != "qsub" {
		return false
	}

	return c.Run != nil && (c.Run.Stage == "step_script" || c.Run.Stage == "build_script")
}

func removeDuplicate(source []string) (target []string) {
	unique := make(map[string]bool)

	for _, val := range source {
		if _, found := unique[val]; !found {
			unique[val] = true
			target = append(target, val)
		}
	}

	return target
}
