package bash

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_authuser"
)

func TestMechanism_targetValidUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	workingShell := &shell{}
	workingShell.build("bash")

	tests := map[string]bashTests{
		"valid command generated": {
			auth: mockAuth_WorkingID(ctrl),
			s:    workingShell,
			assertCommand: func(t *testing.T, cmd *exec.Cmd) {
				assert.NotNil(t, cmd)
				assert.True(t, strings.HasSuffix(cmd.Path, "bash"))
				assert.Equal(t, uint32(1001), cmd.SysProcAttr.Credential.Uid, "target UID")
				assert.Equal(t, uint32(2002), cmd.SysProcAttr.Credential.Gid, "target GID")
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"error encountered by IntegerID": {
			auth: mockAuth_ErrorID(ctrl),
			s:    workingShell,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "error message")
			},
		},
		"improperly generate cmd, nil SysProcAttr caught": {
			auth: mockAuth_WorkingID(ctrl),
			s:    &shell{cmd: nil},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "required cmd structure is nil, ensure proper generation in build()")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := tt.s.targetValidUser(tt.auth)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}

			if tt.assertCommand != nil {
				tt.assertCommand(t, tt.s.cmd)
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

	// GITLAB_AUTH_TOKEN removed
	auth := envparser.UserEnvPrefix + "GITLAB_AUTH_TOKEN"
	os.Setenv(auth, "T0k3n")
	defer os.Unsetenv(auth)

	got := safeEnv(m)
	assert.Equal(t, 8, len(got), "expected safeenv size (length)")
	assert.Contains(t, got, "HOME=user")
	assert.Contains(t, got, cev+"=foo")
	assert.Contains(t, got, jev+"=bar")
	assert.Contains(t, got, "PATH=/usr/bin:/bin:/usr/local/bin:/usr/local/sbin:/usr/sbin")
	assert.NotContains(t, got, auth+"=Tok3n")
}
