// Package seccomp manages bindings for libseccomp.
package seccomp

import (
	"errors"
	"fmt"
	"path/filepath"
	"plugin"

	libseccomp "github.com/seccomp/libseccomp-golang"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/errorhandling"
)

type Factory struct {
	Stage string
	Opt   configure.Options
	Usr   authuser.UserContext
}

var pluginErr error

// Establish generates and enforces all rules for seccomp filters based upon the administratively
// controlled configuration and currently identified job context.
func (f Factory) Establish() (err error) {
	if f.Opt.Auth.Seccomp.Disabled {
		return
	}

	c := f.generate()

	if len(c.rules) == 0 && c.defaultAction != blockAct && c.pluginFile == "" {
		// No rules enforced, process can be skipped.
		return
	}

	if err = c.enable(); err != nil {
		err = errorhandling.NewSeccompError(err)
	}

	return
}

// enable establishes and loads appropriate filters based upon the set of rules.
// Errors generated during this should be observed and result in a system failure.
func (c config) enable() (err error) {
	filter, err := libseccomp.NewFilter(c.defaultAction)
	if err != nil {
		return
	}

	if err = c.applyRules(filter); err != nil {
		return
	}

	err = c.applyPlugin(filter)
	if err != nil {
		return fmt.Errorf("plugin error: %w", err)
	} else if pluginErr != nil {
		return pluginErr
	}

	return filter.Load()
}

func (c config) applyRules(filter *libseccomp.ScmpFilter) error {
	for _, tarRule := range c.rules {
		if tarRule.action == c.defaultAction {
			// Avoid conflicting with default actions.
			continue
		}

		callID, err := libseccomp.GetSyscallFromName(tarRule.callName)
		if err != nil {
			return err
		}

		if len(tarRule.conditions) > 0 {
			var scmpCond []libseccomp.ScmpCondition
			scmpCond, err = establishConditions(tarRule.conditions)
			if err == nil {
				err = filter.AddRuleConditional(callID, tarRule.action, scmpCond)
			}
		} else {
			err = filter.AddRule(callID, tarRule.action)
		}

		if err != nil {
			return err
		}
	}

	return nil
}

func establishConditions(conditions []condition) ([]libseccomp.ScmpCondition, error) {
	var scmpCond []libseccomp.ScmpCondition

	for _, cond := range conditions {
		sc, err := libseccomp.MakeCondition(cond.arg, cond.compare, cond.val)
		if err != nil {
			return scmpCond, err
		}
		scmpCond = append(scmpCond, sc)
	}

	return scmpCond, nil
}

func (c config) applyPlugin(filter *libseccomp.ScmpFilter) error {
	if c.pluginFile == "" {
		return nil
	}

	p, err := plugin.Open(filepath.Clean(c.pluginFile))
	if err != nil {
		return err
	}

	sym, err := p.Lookup("SeccompExpansion")
	if err != nil {
		return err
	}

	expFunc, ok := sym.(func(*libseccomp.ScmpFilter, string) error)
	if !ok {
		return errors.New(
			"unable to locate 'SeccompExpansion(*libseccomp.ScmpFilter, string) error'",
		)
	}

	defer handlePanic()

	return expFunc(filter, c.stage)
}

// handlePanic attempts to gracefully handle a panic caused by an administrative plugin
// by assigning the associated error to the pluginErr variable.
func handlePanic() {
	if r := recover(); r != nil {
		pluginErr = fmt.Errorf("panic encountered in plugin: %v", r)
	}
}
