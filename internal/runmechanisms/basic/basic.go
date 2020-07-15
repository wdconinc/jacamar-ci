// Package basic implements a non-interfering runner interface that
// redirects all input to the undering commander for execution.
package basic

import (
	"fmt"
	"os"
	"os/user"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
)

type mechanism struct {
	cmdr command.Commander
}

func (m *mechanism) JobScriptOutput(script string, stdin ...interface{}) error {
	return m.PipeOutput(strings.TrimSpace(fmt.Sprint(stdin...) + " " + script))
}

func (m *mechanism) JobScriptReturn(script string, stdin ...interface{}) (string, error) {
	return m.ReturnOutput(strings.TrimSpace(fmt.Sprint(stdin...) + " " + script))
}

func (m *mechanism) PipeOutput(stdin string) error {
	return m.cmdr.PipeOutput(stdin)
}

func (m *mechanism) ReturnOutput(stdin string) (string, error) {
	return m.cmdr.ReturnOutput(stdin)
}

func (m *mechanism) CommandDir(dir string) {
	m.cmdr.CommandDir(dir)
}

func (m *mechanism) SigtermReceived() bool {
	return m.cmdr.SigtermReceived()
}

func (m *mechanism) TransferFile(src, dest string, auth authuser.Authorized, msg logging.Messenger) error {
	usr, err := user.Current()
	if err != nil {
		return err
	}

	if usr.Uid == "0" {
		if err := changeOwner(src, auth); err != nil {
			return err
		}
	}

	if err := os.Rename(src, dest); err != nil {
		msg.Warn("Error during file transfer: %s", err.Error())
		return err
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

// NewMechanism generates a basic Runner interface that will insert
// no influence over stdin/script provided.
func NewMechanism(cmdr command.Commander) *mechanism {
	return &mechanism{
		cmdr: cmdr,
	}
}
