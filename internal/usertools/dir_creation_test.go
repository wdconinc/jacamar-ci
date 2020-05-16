package usertools

import (
	"errors"
	"os"
	"os/user"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_authuser"
)

func Test_ConfirmHelperConst(t *testing.T) {
	// At no point should we change this value!
	if FilePermissions != 0700 {
		t.Errorf("Invalid change to dirPermissions constatnt")
	}
}

type dirTests struct {
	au   *mock_authuser.MockAuthorized
	dirs []string
	path string

	assertError    func(t *testing.T, err error)
	assertCreation func(t *testing.T, dirs []string)

	mockCurUsrFactory func() (*user.User, error)
}

func mocksFunctional(ctrl *gomock.Controller) *mock_authuser.MockAuthorized {
	m := mock_authuser.NewMockAuthorized(ctrl)
	m.EXPECT().BaseDir().Return("/var/tmp/ecp").AnyTimes()
	m.EXPECT().BuildsDir().Return("/var/tmp/ecp/builds").AnyTimes()
	m.EXPECT().CacheDir().Return("/var/tmp/ecp/cache").AnyTimes()
	m.EXPECT().ScriptDir().Return("/var/tmp/ecp/script").AnyTimes()
	return m
}

func mocksEmptyBase(ctrl *gomock.Controller) *mock_authuser.MockAuthorized {
	m := mock_authuser.NewMockAuthorized(ctrl)
	m.EXPECT().BaseDir().Return("").MaxTimes(1)
	return m
}

func mocksInvalidBuilds(ctrl *gomock.Controller) *mock_authuser.MockAuthorized {
	m := mock_authuser.NewMockAuthorized(ctrl)
	m.EXPECT().BaseDir().Return("/var/tmp/ecp").AnyTimes()
	m.EXPECT().BuildsDir().Return("/var/tmp/invalid/builds").AnyTimes()
	m.EXPECT().CacheDir().Return("/var/tmp/ecp/cache").AnyTimes()
	m.EXPECT().ScriptDir().Return("/var/tmp/ecp/script").AnyTimes()
	return m
}

func mocksInvalidCache(ctrl *gomock.Controller) *mock_authuser.MockAuthorized {
	m := mock_authuser.NewMockAuthorized(ctrl)
	m.EXPECT().BaseDir().Return("/var/tmp/ecp").AnyTimes()
	m.EXPECT().BuildsDir().Return("/var/tmp/ecp/builds").AnyTimes()
	m.EXPECT().CacheDir().Return("/var/tmp/invalid/cache").AnyTimes()
	m.EXPECT().ScriptDir().Return("/var/tmp/ecp/script").AnyTimes()
	return m
}

func mocksInvalidScript(ctrl *gomock.Controller) *mock_authuser.MockAuthorized {
	m := mock_authuser.NewMockAuthorized(ctrl)
	m.EXPECT().BaseDir().Return("/var/tmp/ecp").AnyTimes()
	m.EXPECT().BuildsDir().Return("/var/tmp/ecp/builds").AnyTimes()
	m.EXPECT().CacheDir().Return("/var/tmp/ecp/cache").AnyTimes()
	m.EXPECT().ScriptDir().Return("/var/tmp/invalid/script").AnyTimes()
	return m
}

func TestCreateDirectories(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	defer os.RemoveAll("/var/tmp/ecp")

	tests := map[string]dirTests{
		"undefined basedir": {
			au: mocksEmptyBase(ctrl),
			assertError: func(t *testing.T, err error) {
				assert.Equal(t, err.Error(), "no base directory defined, verify runner configuration")
			},
		},
		"invalid buildsdir, outside base directory path": {
			au: mocksInvalidBuilds(ctrl),
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"invalid cachedir, outside base directory path": {
			au: mocksInvalidCache(ctrl),
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"invalid scriptdir, outside base directory path": {
			au: mocksInvalidScript(ctrl),
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"functional directory creation process": {
			au:   mocksFunctional(ctrl),
			dirs: []string{"/var/tmp/ecp", "/var/tmp/ecp/builds"},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertCreation: func(t *testing.T, dirs []string) {
				for _, d := range dirs {
					if err := verifyBasePermissions(d); err != nil {
						t.Errorf("invalid directory created: %s", d)
					}
				}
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
				tt.assertCreation(t, tt.dirs)
			}
		})
	}
}

func Test_verifyBasePermissions(t *testing.T) {
	os.Mkdir("/var/tmp/ecp", FilePermissions)
	defer os.RemoveAll("/var/tmp/ecp")

	os.Mkdir("/var/tmp/badpermissions", 0706)
	defer os.RemoveAll("/var/tmp/badpermissions")

	usr, _ := user.Current()

	tests := map[string]dirTests{
		"correct directory permissions found": {
			path: "/var/tmp/ecp",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"home directory specified": {
			path: usr.HomeDir,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"invalid permissions (!= 700) found on directory": {
			path: "/var/tmp/badpermissions",
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"empty target directory specified": {
			path: "",
			assertError: func(t *testing.T, err error) {
				assert.Equal(t, err.Error(), "no base directory defined, verify runner configuration")
			},
		},
		"invalid current user detected": {
			path: "/var/tmp/ecp",
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
			mockCurUsrFactory: func() (*user.User, error) {
				return nil, errors.New("no current user")
			},
		},
		"invalid ownership detected": {
			path: "/var/tmp/ecp",
			assertError: func(t *testing.T, err error) {
				assert.Equal(t, err.Error(), "invalid ownership detected on directory /var/tmp/ecp, this must be manually addressed before jobs can continue")
			},
			mockCurUsrFactory: func() (*user.User, error) {
				return &user.User{Uid: "42"}, nil
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if tt.mockCurUsrFactory != nil {
				curUserFactory = tt.mockCurUsrFactory
			} else {
				curUserFactory = authuser.CurrentUser
			}

			err := verifyBasePermissions(tt.path)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func Test_mkdir(t *testing.T) {
	tarPath := "/var/tmp/Test_mkdir"
	defer os.RemoveAll(tarPath)

	tests := map[string]dirTests{
		"target directory successfully created": {
			dirs: []string{tarPath},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"target directory already exists": {
			dirs: []string{tarPath},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := mkdir(tt.dirs)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}
