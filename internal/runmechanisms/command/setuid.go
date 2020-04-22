package command

import (
	"fmt"
	"os"
	"strings"
	"syscall"

	"gitlab.com/ecp-ci/hpc-executor/internal/authuser"
	"gitlab.com/ecp-ci/hpc-executor/internal/envparser"
)

func changeOwner(file string, validUser authuser.ValidUser) error {
	uid, gid, err := validUser.IntegerID()
	if err != nil {
		return err
	}
	if err := os.Chown(file, uid, gid); err != nil {
		return err
	}
	return nil
}

func (m *mechanism) targetValidUser(validUser authuser.ValidUser) error {
	uid, gid, err := validUser.IntegerID()
	if err != nil {
		return err
	}

	m.cmd.Env = safeEnv(validUser)
	m.cmd.SysProcAttr.Credential = &syscall.Credential{
		Uid: uint32(uid),
		Gid: uint32(gid),
	}

	return nil
}

func safeEnv(validUser authuser.ValidUser) []string {
	var safe []string
	for _, env := range os.Environ() {
		if strings.HasPrefix(env, envparser.UserEnvPrefix) || strings.HasPrefix(env, envparser.StatefulEnvPrefix) {
			safe = append(safe, env)
		}
	}

	sys, build := envparser.ExitCodes()
	safe = append(safe, []string{
		fmt.Sprintf("%s=%d", envparser.SysCodePrefix, sys),
		fmt.Sprintf("%s=%d", envparser.BuildCodePrefix, build),
		fmt.Sprintf("USER=%s", validUser.Username),
		fmt.Sprintf("LOGNAME=%s", validUser.Username),
		fmt.Sprintf("HOME=%s", validUser.HomeDir),
		"PATH=/usr/bin:/bin:/usr/local/bin:/usr/local/sbin:/usr/sbin",
	}...)

	return safe
}
