package bash

import (
	"errors"
	"os"
	"os/exec"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_command"
)

type bashTests struct {
	script    string
	abscmdr   *command.AbstractCommander
	s         *shell
	auth      *mock_authuser.MockAuthorized
	cmdr      *mock_command.MockCommander
	targetEnv map[string]string

	assertError   func(*testing.T, error)
	assertCommand func(*testing.T, *exec.Cmd)
	assertShell   func(*testing.T, *shell)
	assertString  func(*testing.T, string)
}

func setEnv(m map[string]string) {
	for key, value := range m {
		os.Setenv(key, value)
	}
}

func unsetEnv(m map[string]string) {
	for key := range m {
		os.Unsetenv(key)
	}
}

func mockAuth_WorkingID(ctrl *gomock.Controller) *mock_authuser.MockAuthorized {
	m := mock_authuser.NewMockAuthorized(ctrl)
	m.EXPECT().Username().Return("user").AnyTimes()
	m.EXPECT().HomeDir().Return("/home/user").AnyTimes()
	m.EXPECT().IntegerID().Return(1001, 2002, nil).Times(1)
	return m
}

func mockAuth_ErrorID(ctrl *gomock.Controller) *mock_authuser.MockAuthorized {
	m := mock_authuser.NewMockAuthorized(ctrl)
	m.EXPECT().IntegerID().Return(0, 0, errors.New("error message")).MaxTimes(1)
	return m
}

func Test_shell_PipeOutput(t *testing.T) {
	done := make(chan struct{})
	defer close(done)
	bash, _ := (Factory{command.NewAbsCmdr(done)}).CreateStdShell()

	tests := map[string]bashTests{
		"nil command value provided": {
			s: &shell{cmd: nil},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "command (exec.Cmd) not found, verify properly built")
			},
		},
		"exit 0 command, successfully executed": {
			s:      bash,
			script: `echo "hello" && exit 0`,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertString: func(t *testing.T, s string) {
				assert.Contains(t, s, "hello")
			},
		},
		"exit 1 command, successfully executed": {
			s:      bash,
			script: `echo "hello" && exit 1`,
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
			assertString: func(t *testing.T, s string) {
				assert.Contains(t, s, "hello")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := tt.s.PipeOutput(tt.script)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func Test_shell_ReturnOutput(t *testing.T) {
	done := make(chan struct{})
	defer close(done)
	bash, _ := (Factory{command.NewAbsCmdr(done)}).CreateStdShell()

	tests := map[string]bashTests{
		"nil command value provided": {
			s: &shell{cmd: nil},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "command (exec.Cmd) not found, verify properly built")
			},
		},
		"exit 0 command, successfully executed": {
			s:      bash,
			script: `echo "hello" && exit 0`,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertString: func(t *testing.T, s string) {
				assert.Contains(t, s, "hello")
			},
		},
		"exit 1 command, successfully executed": {
			s:      bash,
			script: `echo "hello" && exit 1`,
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
			assertString: func(t *testing.T, s string) {
				assert.Contains(t, s, "hello")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := tt.s.ReturnOutput(tt.script)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertString != nil {
				tt.assertString(t, got)
			}
		})
	}
}

func TestFactory_CreateStdShell(t *testing.T) {
	done := make(chan struct{})
	defer close(done)

	tests := map[string]bashTests{
		"avoid panic by catching improper factory": {
			abscmdr: nil,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "AbstractCommander structure is nil, verify factory for CreateStdShell")
			},
		},
		"valid standard bash command generated": {
			abscmdr: command.NewAbsCmdr(done),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertShell: func(t *testing.T, s *shell) {
				assert.NotNil(t, s.cmd)
				bp, _ := exec.LookPath("bash")
				assert.Equal(t, bp, s.cmd.Path)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			f := Factory{tt.abscmdr}
			s, err := f.CreateStdShell()

			if tt.assertShell != nil {
				tt.assertShell(t, s)
			}
			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func TestFactory_CreateBaseShell(t *testing.T) {
	done := make(chan struct{})
	defer close(done)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	m := mock_authuser.NewMockAuthorized(ctrl)
	m.EXPECT().HomeDir().Return("/home/user").Times(3)

	tests := map[string]bashTests{
		"avoid panic by catching improper factory": {
			abscmdr: nil,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "AbstractCommander structure is nil, verify factory for CreateBaseShell")
			},
		},
		"valid base bash command generated": {
			auth:    m,
			abscmdr: command.NewAbsCmdr(done),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertShell: func(t *testing.T, s *shell) {
				assert.NotNil(t, s.cmd)
				ep, _ := exec.LookPath("env")
				assert.Equal(t, ep, s.cmd.Path)
			},
		},
		"base command generated, no Bash profiled enabled": {
			targetEnv: map[string]string{
				envparser.UserEnvPrefix + "JACAMAR_NO_BASH_PROFILE": "true",
			},
			auth:    m,
			abscmdr: command.NewAbsCmdr(done),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertShell: func(t *testing.T, s *shell) {
				assert.NotNil(t, s.cmd)
				// Specifying --noprofile will result in no PATH.
				out, err := s.ReturnOutput("env | grep PATH | echo pass")
				assert.NoError(t, err)
				assert.Equal(t, "pass\n", out)
			},
		},
		"base command generated, source /etc/profile only": {
			targetEnv: map[string]string{
				envparser.UserEnvPrefix + "JACAMAR_ETC_PROFILE_ONLY": "true",
			},
			auth:    m,
			abscmdr: command.NewAbsCmdr(done),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertShell: func(t *testing.T, s *shell) {
				assert.NotNil(t, s.cmd)
				// Source /etc/project will establish a PATH.
				out, err := s.ReturnOutput("env | grep PATH")
				assert.NoError(t, err)
				assert.NotEmpty(t, out)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			setEnv(tt.targetEnv)
			defer unsetEnv(tt.targetEnv)

			f := Factory{tt.abscmdr}
			s, err := f.CreateBaseShell(tt.auth)

			if tt.assertShell != nil {
				tt.assertShell(t, s)
			}
			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func TestFactory_CreateSetuidShell(t *testing.T) {
	done := make(chan struct{})
	defer close(done)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tests := map[string]bashTests{
		"avoid panic by catching improper factory": {
			abscmdr: nil,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "AbstractCommander structure is nil, verify factory for CreateSetuidShell")
			},
		},
		"error attempting to validate target use context": {
			auth:    mockAuth_ErrorID(ctrl),
			abscmdr: command.NewAbsCmdr(done),
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unable to generate setuid command: error message")
			},
		},
		"valid setuid bash command generated": {
			auth:    mockAuth_WorkingID(ctrl),
			abscmdr: command.NewAbsCmdr(done),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertShell: func(t *testing.T, s *shell) {
				assert.NotNil(t, s.cmd)
				bp, _ := exec.LookPath("bash")
				assert.Equal(t, bp, s.cmd.Path)
				assert.Equal(t, uint32(1001), s.cmd.SysProcAttr.Credential.Uid)
			},
		},
		"SigtermReceived functions correctly against defaults": {
			auth:    mockAuth_WorkingID(ctrl),
			abscmdr: command.NewAbsCmdr(done),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertShell: func(t *testing.T, s *shell) {
				assert.False(t, s.SigtermReceived(), "default SigtermReceived must be false")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			f := Factory{tt.abscmdr}
			s, err := f.CreateSetuidShell(tt.auth)

			if tt.assertShell != nil {
				tt.assertShell(t, s)
			}
			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}
