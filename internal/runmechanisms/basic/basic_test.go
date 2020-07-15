package basic

import (
	"errors"
	"io/ioutil"
	"os"
	"os/user"
	"strconv"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_command"
)

// basicTests are as the name of the package implies since there is
// little done to influence the provided job script/commands. However,
// we still need to verify expected functionality at all time.
type basicTests struct {
	src  string
	dest string
	auth *mock_authuser.MockAuthorized
	msg  logging.Messenger

	assertError  func(*testing.T, error)
	assertString func(*testing.T, string)
}

// Once we've moved away from relyin on chown this can be removed.
func Test_TransferFile(t *testing.T) {
	usr, _ := user.Current()
	uid, _ := strconv.Atoi(usr.Uid)
	gid, _ := strconv.Atoi(usr.Gid)

	if uid != 0 {
		t.Skip("Must be root for changeOwner test")
	}

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	correct := mock_authuser.NewMockAuthorized(ctrl)
	correct.EXPECT().IntegerID().Return(uid, gid, nil).MaxTimes(2)
	chownErr := mock_authuser.NewMockAuthorized(ctrl)
	chownErr.EXPECT().IntegerID().Return(-1, -1, nil).MaxTimes(1)
	idErr := mock_authuser.NewMockAuthorized(ctrl)
	idErr.EXPECT().IntegerID().Return(0, 0, errors.New("error message")).MaxTimes(1)

	// Source file
	fSrc, err := ioutil.TempFile(os.TempDir(), "Test_changeOwner")
	assert.NoError(t, err, "error creating test file")
	defer os.Remove(fSrc.Name())

	// Destination file
	fDest, err := ioutil.TempFile(os.TempDir(), "Test_changeOwner")
	assert.NoError(t, err, "error creating test file")
	defer os.Remove(fDest.Name())

	tests := map[string]basicTests{
		"chown error encountered, no src providee": {
			auth: chownErr,
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"error identifying IntegerID, failed chown command": {
			src:  fSrc.Name(),
			auth: idErr,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "error message")
			},
		},
		"error during rename encountered, not dest provided": {
			src:  fSrc.Name(),
			msg:  logging.NewMessenger(),
			auth: correct,
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"source file correctly transferered to destination": {
			src:  fSrc.Name(),
			dest: fDest.Name(),
			auth: correct,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			m := &mechanism{}

			err := m.TransferFile(tt.src, tt.dest, tt.auth, tt.msg)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func TestNewMechanism(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	stdin := "stdin"
	script := "script"

	m := mock_command.NewMockCommander(ctrl)
	m.EXPECT().PipeOutput(stdin + " " + script).Return(nil).Times(1)
	m.EXPECT().PipeOutput(stdin).Return(nil).Times(1)
	m.EXPECT().ReturnOutput(stdin+" "+script).Return("out", nil).Times(1)
	m.EXPECT().ReturnOutput(stdin).Return("out", nil).Times(1)
	m.EXPECT().CommandDir(stdin).Times(1)
	m.EXPECT().SigtermReceived().Return(true).Times(1)

	t.Run("verify no alterations made by basic implementation of runner interface", func(t *testing.T) {
		r := NewMechanism(m)

		// We are going to ignore returns and just rely on
		// the expectations of the MockCommander.
		r.JobScriptOutput(script, stdin)
		r.JobScriptReturn(script, stdin)
		r.PipeOutput(stdin)
		r.ReturnOutput(stdin)
		r.CommandDir(stdin)
		r.SigtermReceived()
	})
}
