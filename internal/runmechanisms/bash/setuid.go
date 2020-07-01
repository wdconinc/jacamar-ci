package bash

import (
	"fmt"
	"os"
	"strings"
	"syscall"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

func (m *mechanism) targetValidUser(au authuser.Authorized) error {
	uid, gid, err := au.IntegerID()
	if err != nil {
		return err
	}

	m.cmd.Env = safeEnv(au)
	m.cmd.SysProcAttr.Credential = &syscall.Credential{
		Uid:         uint32(uid),
		Gid:         uint32(gid),
		Groups:      []uint32{},
		NoSetGroups: true,
	}

	return nil
}

func changeOwner(file string, au authuser.Authorized) error {
	uid, gid, err := au.IntegerID()
	if err != nil {
		return err
	}

	err = os.Chown(file, uid, gid)
	return err
}

func safeEnv(au authuser.Authorized) []string {
	var safe []string
	for _, env := range os.Environ() {
		if strings.HasPrefix(env, envparser.UserEnvPrefix) || strings.HasPrefix(env, envparser.StatefulEnvPrefix) {
			if strings.HasPrefix(env, envparser.UserEnvPrefix+"GITLAB_AUTH_TOKEN") {
				// TODO (paulbry) remove after payload enhanced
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
