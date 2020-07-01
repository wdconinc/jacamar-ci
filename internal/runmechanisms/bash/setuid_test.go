package bash

import (
	"errors"
	"io/ioutil"
	"os"
	"os/exec"
	"os/user"
	"strconv"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_authuser"
)

func TestMechanism_targetValidUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	t1 := mock_authuser.NewMockAuthorized(ctrl)
	t1.EXPECT().Username().Return("user").AnyTimes()
	t1.EXPECT().IntegerID().Return(1001, 2002, nil).MaxTimes(1)

	t2 := mock_authuser.NewMockAuthorized(ctrl)
	t2.EXPECT().IntegerID().Return(0, 0, errors.New("error message")).MaxTimes(1)

	tests := map[string]bashTests{
		"valid command generated": {
			auth: t1,
			assertCommand: func(t *testing.T, cmd *exec.Cmd) {
				assert.NotNil(t, cmd)
				assert.Equal(t, "/bin/bash", cmd.Path)
				assert.Equal(t, uint32(1001), cmd.SysProcAttr.Credential.Uid, "target UID")
				assert.Equal(t, uint32(2002), cmd.SysProcAttr.Credential.Gid, "target GID")
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"error encountered by IntegerID": {
			auth: t2,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "error message")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			m := &mechanism{}
			m.build("bash")

			err := m.targetValidUser(tt.auth)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}

			if tt.assertCommand != nil {
				tt.assertCommand(t, m.cmd)
			}
		})
	}
}

func Test_changeOwner(t *testing.T) {
	usr, _ := user.Current()
	uid, _ := strconv.Atoi(usr.Uid)
	gid, _ := strconv.Atoi(usr.Gid)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	correct := mock_authuser.NewMockAuthorized(ctrl)
	correct.EXPECT().IntegerID().Return(uid, gid, nil).MaxTimes(1)

	chownErr := mock_authuser.NewMockAuthorized(ctrl)
	chownErr.EXPECT().IntegerID().Return(-1, -1, nil).MaxTimes(1)

	idErr := mock_authuser.NewMockAuthorized(ctrl)
	idErr.EXPECT().IntegerID().Return(0, 0, errors.New("error message")).MaxTimes(1)

	//cwd, _ := os.Getwd()
	f, err := ioutil.TempFile("../../../.test", "Test_changeOwner")
	if err != nil {
		assert.NoError(t, err, "error creating test file")
		return
	}
	defer os.Remove(f.Name())

	tests := map[string]bashTests{
		"file correct transferered": {
			script: f.Name(),
			auth:   correct,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"chown error encountered": {
			script: "",
			auth:   chownErr,
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"error identifying IntegerID": {
			script: f.Name(),
			auth:   idErr,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "error message")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := changeOwner(tt.script, tt.auth)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func Test_safeEnv(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	m := mock_authuser.NewMockAuthorized(ctrl)
	m.EXPECT().Username().Return("user").AnyTimes()

	// Custom executor env variable
	cev := envparser.UserEnvPrefix + "TEST"
	os.Setenv(cev, "foo")
	defer os.Unsetenv(cev)

	// Job (stateful) env variable
	jev := envparser.StatefulEnvPrefix + "TEST"
	os.Setenv(jev, "bar")
	defer os.Unsetenv(jev)

	got := safeEnv(m)
	assert.Equal(t, 8, len(got), "expected safeenv size (length)")
	assert.Contains(t, got, "HOME=user")
	assert.Contains(t, got, cev+"=foo")
	assert.Contains(t, got, jev+"=bar")
	assert.Contains(t, got, "PATH=/usr/bin:/bin:/usr/local/bin:/usr/local/sbin:/usr/sbin")
}
