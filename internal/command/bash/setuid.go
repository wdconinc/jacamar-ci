package bash

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

func (s *shell) targetValidUser(au authuser.Authorized) error {
	uid, gid, err := au.IntegerID()
	if err != nil {
		return err
	}

	if s.cmd == nil || s.cmd.SysProcAttr == nil {
		return errors.New("required cmd structure is nil, ensure proper generation in build()")
	}

	s.cmd.Env = safeEnv(au)

	s.cmd.SysProcAttr.Credential = &syscall.Credential{
		Uid:         uint32(uid),
		Gid:         uint32(gid),
		Groups:      []uint32{},
		NoSetGroups: true,
	}

	return nil
}

func safeEnv(au authuser.Authorized) []string {
	var safe []string
	for _, env := range os.Environ() {
		if strings.HasPrefix(env, envparser.UserEnvPrefix) || strings.HasPrefix(env, envparser.StatefulEnvPrefix) {
			// Federated server still provides an auth token via environment variables.
			if strings.HasPrefix(env, envparser.UserEnvPrefix+"GITLAB_AUTH_TOKEN") {
				continue
			}
			safe = append(safe, env)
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
