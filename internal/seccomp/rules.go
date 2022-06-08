//go:build linux
// +build linux

package seccomp

import (
	"syscall"

	libseccomp "github.com/seccomp/libseccomp-golang"
	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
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

type config struct {
	// defaultAction to be observed in filter.
	defaultAction libseccomp.ScmpAction
	// pluginFile (optional feature) to be used after filters established (prior to load).
	pluginFile string
	stage      string
	// rules complete list of all configured and internal that must be enabled.
	rules []rule
	// adminRules all configured calls and associated actions (block/allow).
	adminRules map[string]libseccomp.ScmpAction
}

type rule struct {
	callName   string
	action     libseccomp.ScmpAction
	conditions []condition
}

type condition struct {
	compare libseccomp.ScmpCompareOp
	arg     uint
	val     uint64
}

func (f Factory) generate() (c config) {
	if f.Opt.Auth.Seccomp.BlockAll {
		c.defaultAction = blockAct
	} else {
		c.defaultAction = allowAct
	}

	c.adminRules = make(map[string]libseccomp.ScmpAction)
	if !f.Opt.Auth.Seccomp.BlockAll {
		applyAdminRules(&c, blockAct, f.Opt.Auth.Seccomp.BlockCalls)
	}
	applyAdminRules(&c, allowAct, f.Opt.Auth.Seccomp.AllowCalls)

	setuidRules(&c, f.Opt)
	downscopeRules(&c, f.Opt, f.Usr)

	if f.Opt.Auth.Seccomp.FFEnablePlugin {
		// observe plugin feature flag
		c.pluginFile = f.Opt.Auth.Seccomp.FilterPlugin
		c.stage = f.Stage
	}

	return
}

func applyAdminRules(c *config, action libseccomp.ScmpAction, list []string) {
	for _, v := range list {
		c.adminRules[v] = action
		c.rules = append(c.rules, rule{
			callName: v,
			action:   action,
		})
	}
}

func setuidRules(c *config, opt configure.Options) {
	if opt.Auth.Downscope == "setuid" {
		// Defined actions that would block all uses of 'ioctl' take priority.
		if opt.Auth.Seccomp.TTYRules && c.adminRules["ioctl"] != blockAct {
			ir := rule{
				callName: "ioctl",
				action:   blockAct,
				conditions: []condition{
					{
						compare: libseccomp.CompareEqual,
						arg:     1,
						val:     syscall.TIOCSTI,
					},
				},
			}
			c.rules = append(c.rules, ir)
		}
	}
}

func downscopeRules(c *config, opt configure.Options, usr authuser.UserContext) {
	if opt.Auth.Downscope == "setuid" {
		// Defined actions that would block setuid/setgid directly conflict with
		// the downscope method an admin defined and errors should be raised here.
		if opt.Auth.Seccomp.LimitSetuid {
			uid := rule{
				callName: "setuid",
				action:   blockAct,
				conditions: []condition{
					{
						compare: libseccomp.CompareNotEqual,
						arg:     0,
						val:     uint64(usr.UID),
					},
				},
			}
			gid := rule{
				callName: "setgid",
				action:   blockAct,
				conditions: []condition{
					{
						compare: libseccomp.CompareNotEqual,
						arg:     0,
						val:     uint64(usr.GID),
					},
				},
			}
			c.rules = append(c.rules, uid, gid)
		}
	}
}
