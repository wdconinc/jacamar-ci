package usertools

import (
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"os/user"
	"strconv"
	"syscall"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_authuser"
)

type dirTests struct {
	dir dirInfo
	au  *mock_authuser.MockAuthorized

	mockCurUsrFactory func() (*user.User, error)

	assertError    func(*testing.T, error)
	assertPath     func(*testing.T, string)
	assertCreation func(*testing.T, []string)
}

func mocksFunctional(ctrl *gomock.Controller, path string) *mock_authuser.MockAuthorized {
	m := mock_authuser.NewMockAuthorized(ctrl)
	m.EXPECT().CIUser().Return(authuser.UserContext{
		BaseDir:   path,
		BuildsDir: path + "/builds",
		CacheDir:  path + "/cache",
		ScriptDir: path + "/script",
	}).AnyTimes()
	return m
}

func mocksEmptyBase(ctrl *gomock.Controller) *mock_authuser.MockAuthorized {
	m := mock_authuser.NewMockAuthorized(ctrl)
	m.EXPECT().CIUser().Return(authuser.UserContext{
		BaseDir:   "",
		BuildsDir: "/var/tmp/ci/builds",
		CacheDir:  "/var/tmp/ci/cache",
		ScriptDir: "/var/tmp/ci/script",
	}).AnyTimes()
	return m
}

func mocksInvalidBuilds(ctrl *gomock.Controller) *mock_authuser.MockAuthorized {
	m := mock_authuser.NewMockAuthorized(ctrl)
	m.EXPECT().CIUser().Return(authuser.UserContext{
		BaseDir:   "/var/tmp/ci",
		BuildsDir: "/var/tmp",
		CacheDir:  "/var/tmp/ci/cache",
		ScriptDir: "/var/tmp/ci/script",
	}).AnyTimes()
	return m
}

func TestCreateDirectories(t *testing.T) {
	baseDir := t.TempDir() + "/ci-dir"
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tests := map[string]dirTests{
		"undefined basedir": {
			au: mocksEmptyBase(ctrl),
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "no base directory defined, verify runner configuration")
			},
		},
		"functional directory creation process": {
			au: mocksFunctional(ctrl, baseDir),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertCreation: func(t *testing.T, dirs []string) {
				for _, d := range dirs {
					info, err := os.Stat(d)
					assert.NoError(t, err)
					assert.Equal(t, "drwx------", info.Mode().String())
				}
			},
		},
		"invalid custom builds directory defined": {
			au: mocksInvalidBuilds(ctrl),
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := CreateDirectories(tt.au)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertCreation != nil {
				usrCtx := tt.au.CIUser()
				dirs := []string{
					usrCtx.BaseDir,
					usrCtx.BuildsDir,
					usrCtx.CacheDir,
					usrCtx.ScriptDir,
				}
				tt.assertCreation(t, dirs)
			}
		})
	}
}

func Test_verifyBasePermissions(t *testing.T) {
	goodDir, _ := ioutil.TempDir(t.TempDir(), "ci-permissions")
	goodDirStat, _ := os.Stat(goodDir)

	badPerm, _ := ioutil.TempDir(t.TempDir(), "bad-permissions")
	_ = os.Chmod(badPerm, 0706) // Bypass syscall to umask
	badPermStat, _ := os.Stat(badPerm)

	// allow setgid
	goodPerm, _ := ioutil.TempDir(t.TempDir(), "good-permissions")
	_ = os.Chmod(goodPerm, 0700|os.ModeSetgid) // Bypass syscall to umask
	goodPermStat, _ := os.Stat(goodPerm)

	// create a temporary file to make sure it fails the directory test
	badFile, _ := ioutil.TempFile(t.TempDir(), "not-a-dir")
	badFileStat, _ := badFile.Stat()

	tests := map[string]dirTests{
		"correct directory permissions found": {
			dir: dirInfo{
				path: goodDir,
				info: goodDirStat,
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"file provided": {
			dir: dirInfo{
				path: badFile.Name(),
				info: badFileStat,
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t,
					err,
					fmt.Sprintf(
						"%s is not a directory, this must be manually addressed",
						badFile.Name(),
					),
				)
			},
		},
		"invalid permissions (!= 700) found on directory": {
			dir: dirInfo{
				path: badPerm,
				info: badPermStat,
			},
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"undefined file info pointer": {
			dir: dirInfo{
				path: goodDir,
				info: nil,
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"invalid current user detected": {
			dir: dirInfo{
				path: goodDir,
				info: goodDirStat,
			},
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
			mockCurUsrFactory: func() (*user.User, error) {
				return nil, errors.New("no current user")
			},
		},
		"invalid ownership detected": {
			dir: dirInfo{
				path: goodDir,
				info: goodDirStat,
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t,
					err,
					fmt.Sprintf(
						"invalid ownership detected on directory %s, this must be manually addressed",
						goodDir,
					),
				)
			},
			mockCurUsrFactory: func() (*user.User, error) {
				return &user.User{Uid: "42"}, nil
			},
		},
		"allow setgid": {
			dir: dirInfo{
				path: goodPerm,
				info: goodPermStat,
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}

	// Configuration issue currently experienced with OpenShift testing deployment.
	usr, _ := user.Current()
	homeStat, _ := os.Stat(usr.HomeDir)
	if usr.HomeDir != "/tmp" {
		tests["home directory specified"] = dirTests{
			dir: dirInfo{
				path: usr.HomeDir,
				info: homeStat,
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		}
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if tt.mockCurUsrFactory != nil {
				curUserFactory = tt.mockCurUsrFactory
			} else {
				curUserFactory = authuser.CurrentUser
			}

			err := tt.dir.verifyBasePermissions()

			// reset factory
			curUserFactory = authuser.CurrentUser

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func Test_mkdir(t *testing.T) {
	tarPath := t.TempDir()

	tests := map[string]dirTests{
		"target directory successfully created": {
			dir: dirInfo{
				path: tarPath,
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertPath: func(t *testing.T, s string) {
				info, _ := os.Stat(s)
				assert.True(t, info.Mode().IsDir())
				assert.Equal(t, "drwx------", info.Mode().String())

				curUser, _ := user.Current()
				stats := info.Sys().(*syscall.Stat_t)
				assert.Equal(t, curUser.Uid, strconv.FormatUint(uint64(stats.Uid), 10))
				assert.Equal(t, curUser.Gid, strconv.FormatUint(uint64(stats.Gid), 10))
			},
		},
		"target directory already exists": {
			dir: dirInfo{
				path: tarPath,
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertPath: func(t *testing.T, s string) {
				info, _ := os.Stat(s)
				assert.True(t, info.Mode().IsDir())
				assert.Equal(t, "drwx------", info.Mode().String())
			},
		},
		"mkdir error observed": {
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := tt.dir.mkdir()

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertPath != nil {
				tt.assertPath(t, tt.dir.path)
			}
		})
	}
}
