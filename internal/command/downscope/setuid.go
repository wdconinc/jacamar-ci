package downscope

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

// CreateSetuidShell generates a setuid enabled shell targeting the authorized user.
// Upon successful creation a command ($ bash) will be defined for future
// runs, via stdin. Runs are always presented with a controlled command environment. Only
// custom executor defined variables (e.g. CUSTOM_ENV_) will be replicated. It is
// expected that this is used as part of a Jacamar-Auth application when downscoping is specified.
func (f Factory) CreateSetuidShell(state envparser.StatefulEnv) (*shell, error) {
	s := &shell{
		abs: f.AbsCmdr,
		cmd: nil,
	}

	name, args := command.JacamarCmd(f.Cfg.Auth(), f.Concrete)
	s.build(name, args...)

	if err := s.targetValidUser(f.AuthUser); err != nil {
		return nil, fmt.Errorf("unable to generate setuid command: %w", err)
	}
	s.cmd.Env = safeEnv(f.AuthUser, f.Cfg.Auth().Broker.URL != "", state.BrokerToken)
	s.CommandDir(f.AuthUser.HomeDir())

	return s, nil
}

func (s *shell) targetValidUser(au authuser.Authorized) error {
	uid, gid, err := au.IntegerID()
	if err != nil {
		return err
	}

	if s.cmd == nil || s.cmd.SysProcAttr == nil {
		return errors.New(
			"required cmd structure is nil, ensure proper generation in build()",
		)
	}

	s.cmd.SysProcAttr.Credential = &syscall.Credential{
		Uid:         uint32(uid),
		Gid:         uint32(gid),
		Groups:      au.Groups(),
		NoSetGroups: false,
	}

	return nil
}

func safeEnv(au authuser.Authorized, broker bool, brokerToken string) []string {
	var safe []string
	for _, e := range os.Environ() {
		if envparser.SupportedPrefix(e) {
			if strings.HasPrefix(e, envparser.UserEnvPrefix+"CI_JOB_JWT") {
				// Jacamar does not required CI_JOB_JWT so remove by default,
				continue
			}

			if broker {
				e = strings.ReplaceAll(e, envparser.TrustJobToken(), brokerToken)
			}

			safe = append(safe, e)
		}
	}

	name := au.Username()
	sys, build := envparser.ExitCodes()

	safe = append(safe, []string{
		fmt.Sprintf("%s=%d", envparser.SysCodePrefix, sys),
		fmt.Sprintf("%s=%d", envparser.BuildCodePrefix, build),
		fmt.Sprintf("USER=%s", name),
		fmt.Sprintf("LOGNAME=%s", name),
		fmt.Sprintf("HOME=%s", name),
		"PATH=/usr/bin:/bin:/usr/local/bin:/usr/local/sbin:/usr/sbin",
	}...)

	return safe
}
