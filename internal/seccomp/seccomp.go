package seccomp

import "gitlab.com/ecp-ci/jacamar-ci/internal/configure"

type Rules struct {
	disabled bool
	blocked  []string
}

// Establish create rules for establishment of seccomp filters based upon the administratively
// controlled Jacamar configuration.
func Establish(cfg configure.Auth) (r Rules) {
	if cfg.Seccomp.Disabled {
		r.disabled = true
		return
	}

	setuid(&r, cfg)

	r.blocked = removeDuplicate(append(r.blocked, cfg.Seccomp.BlockCalls...))

	return
}

func setuid(r *Rules, cfg configure.Auth) {
	if cfg.Downscope == "setuid" {
		r.blocked = append(r.blocked, "ioctl")
	}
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
