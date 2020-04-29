package usertools

import (
	"os"
	"os/user"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"gitlab.com/ecp-ci/hpc-executor/internal/mocks"
)

func Test_ConfirmHelperConst(t *testing.T) {
	if dirPermissions != 0700 {
		t.Errorf("Invalid change to dirPermissions constatnt")
	}
}

func Test_verifyBasePermissions(t *testing.T) {
	os.Mkdir("/var/tmp/ecp", dirPermissions)
	defer os.RemoveAll("/var/tmp/ecp")

	os.Mkdir("/var/tmp/badpermissions", 0706)
	defer os.RemoveAll("/var/tmp/badpermissions")

	usr, _ := user.Current()

	type args struct {
		path string
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name:    "Correct structure",
			args:    args{"/var/tmp/ecp"},
			wantErr: false,
		}, {
			name:    "Already exists",
			args:    args{usr.HomeDir},
			wantErr: false,
		}, {
			name:    "Incorrect permissions",
			args:    args{"/var/tmp/badpermissions"},
			wantErr: true,
		},
		{
			name:    "Empty path",
			args:    args{""},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := verifyBasePermissions(tt.args.path); (err != nil) != tt.wantErr {
				t.Errorf("verifyBasePermissions() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

type dirTests struct {
	au   *mocks.MockAuthorized
	dirs []string

	wantErr bool

	assertErrorMsg func(t *testing.T, err error)
	assertCreation func(t *testing.T, dirs []string)
}

func mocksFunctional(ctrl *gomock.Controller) *mocks.MockAuthorized {
	m := mocks.NewMockAuthorized(ctrl)
	m.EXPECT().BaseDir().Return("/var/tmp/ecp").AnyTimes()
	m.EXPECT().BuildsDir().Return("/var/tmp/ecp/builds").AnyTimes()
	m.EXPECT().CacheDir().Return("/var/tmp/ecp/cache").AnyTimes()
	m.EXPECT().ScriptDir().Return("/var/tmp/ecp/script").AnyTimes()
	return m
}

func mocksEmptyBase(ctrl *gomock.Controller) *mocks.MockAuthorized {
	m := mocks.NewMockAuthorized(ctrl)
	m.EXPECT().BaseDir().Return("").MaxTimes(1)
	return m
}

func mocksInvalidBuilds(ctrl *gomock.Controller) *mocks.MockAuthorized {
	m := mocks.NewMockAuthorized(ctrl)
	m.EXPECT().BaseDir().Return("/var/tmp/ecp").AnyTimes()
	m.EXPECT().BuildsDir().Return("/var/tmp/invalid/builds").AnyTimes()
	m.EXPECT().CacheDir().Return("/var/tmp/ecp/cache").AnyTimes()
	m.EXPECT().ScriptDir().Return("/var/tmp/ecp/script").AnyTimes()
	return m
}

func mocksInvalidCache(ctrl *gomock.Controller) *mocks.MockAuthorized {
	m := mocks.NewMockAuthorized(ctrl)
	m.EXPECT().BaseDir().Return("/var/tmp/ecp").AnyTimes()
	m.EXPECT().BuildsDir().Return("/var/tmp/ecp/builds").AnyTimes()
	m.EXPECT().CacheDir().Return("/var/tmp/invalid/cache").AnyTimes()
	m.EXPECT().ScriptDir().Return("/var/tmp/ecp/script").AnyTimes()
	return m
}

func mocksInvalidScript(ctrl *gomock.Controller) *mocks.MockAuthorized {
	m := mocks.NewMockAuthorized(ctrl)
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
		"CreateDirectories  - undefined base": {
			au:      mocksEmptyBase(ctrl),
			wantErr: true,
			assertErrorMsg: func(t *testing.T, err error) {
				assert.Equal(t, err.Error(), "no base directory defined, verify runner configuration")
			},
		},
		"CreateDirectories - invalid builds": {
			au:      mocksInvalidBuilds(ctrl),
			wantErr: true,
		},
		"CreateDirectories - invalid cache": {
			au:      mocksInvalidCache(ctrl),
			wantErr: true,
		},
		"CreateDirectories - invalid script": {
			au:      mocksInvalidScript(ctrl),
			wantErr: true,
		},
		"CreateDirectories - functional": {
			au:      mocksFunctional(ctrl),
			dirs:    []string{"/var/tmp/ecp", "/var/tmp/ecp/builds"},
			wantErr: false,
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

			if tt.wantErr {
				assert.NotNil(t, err, "error expected")
			} else {
				assert.Nil(t, err, "no error expected")
			}

			if tt.assertErrorMsg != nil {
				tt.assertErrorMsg(t, err)
			}

			if tt.assertCreation != nil {
				tt.assertCreation(t, tt.dirs)
			}
		})
	}
}
