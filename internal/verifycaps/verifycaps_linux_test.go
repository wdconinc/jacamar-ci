package verifycaps

import (
	"os"
	"os/user"
	"runtime"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"kernel.org/pub/linux/libs/security/libcap/cap"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_logging"
)

func Test_checkFile(t *testing.T) {
	usr, _ := user.Current()
	if runtime.GOOS != "linux" && usr.Uid == "0" {
		t.Skip("tests only for Linux w/Root")
	}

	tests := map[string]struct {
		path        string
		mockFile    func(*testing.T, string)
		assertError func(*testing.T, error)
	}{
		"unable to locate jacamar-auth binary": {
			path: "/invalid/file/path/auth.exe",
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unable to evaluate path for Jacamar-Auth executable")
			},
		},
		"no capabilities found on file": {
			path: "/bin/bash",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"capabilities, 755 binary": {
			path: t.TempDir() + "/permissions.755",
			mockFile: func(t *testing.T, s string) {
				file, err := os.Create(s)
				assert.NoError(t, err, "generating test file")
				file.Close()

				_ = os.Chmod(s, 0755)
				caps, _ := cap.FromText("cap_setgid,cap_setuid=ep")
				err = caps.SetFile(s)
				assert.NoError(t, err, "failed to set test capabilities")
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "binary capabilities detected, ensure all group/world file permissions removed from Jacamar-Auth")
			},
		},
		"capabilities, valid binary": {
			path: t.TempDir() + "/permissions.700",
			mockFile: func(t *testing.T, s string) {
				file, err := os.Create(s)
				assert.NoError(t, err, "generating test file")
				file.Close()

				_ = os.Chmod(s, 0700)
				caps, _ := cap.FromText("cap_setgid,cap_setuid=ep")
				err = caps.SetFile(s)
				assert.NoError(t, err, "failed to set test capabilities")
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"capabilities, invalid setuid/setgid permissions": {
			path: t.TempDir() + "/permissions.invalid",
			mockFile: func(t *testing.T, s string) {
				file, err := os.Create(s)
				assert.NoError(t, err, "generating test file")
				file.Close()

				_ = os.Chmod(s, 0700)
				caps, _ := cap.FromText("cap_setgid,cap_setuid=pie")
				err = caps.SetFile(s)
				assert.NoError(t, err, "failed to set test capabilities")
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "capabilities inheritable (cap_setgid,cap_setuid=eip), only effective/permitted")
			},
		},
		"capabilities, valid binary with chown": {
			path: t.TempDir() + "/permissions.chown",
			mockFile: func(t *testing.T, s string) {
				file, err := os.Create(s)
				assert.NoError(t, err, "generating test file")
				file.Close()

				_ = os.Chmod(s, 0700)
				caps, _ := cap.FromText("cap_chown,cap_setgid,cap_setuid=ep")
				err = caps.SetFile(s)
				assert.NoError(t, err, "failed to set test capabilities")
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"capabilities, valid binary with 500": {
			path: t.TempDir() + "/permissions.500",
			mockFile: func(t *testing.T, s string) {
				file, err := os.Create(s)
				assert.NoError(t, err, "generating test file")
				file.Close()

				_ = os.Chmod(s, 0500)
				caps, _ := cap.FromText("cap_setgid,cap_setuid=ep")
				err = caps.SetFile(s)
				assert.NoError(t, err, "failed to set test capabilities")
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if tt.mockFile != nil {
				tt.mockFile(t, tt.path)
			}

			err := checkFile(tt.path)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func TestRestrictCapabilities(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	msg := mock_logging.NewMockMessenger(ctrl)

	tests := map[string]struct {
		c       arguments.ConcreteArgs
		msg     logging.Messenger
		sysExit func()
	}{
		"no capabilities detected": {
			c: arguments.ConcreteArgs{
				Config: &arguments.ConfigCmd{},
			},
			msg: msg,
			sysExit: func() {
				assert.True(t, false, "sysExit triggered incorrectly")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			RestrictCapabilities(tt.c, tt.msg, tt.sysExit)
		})
	}
}
