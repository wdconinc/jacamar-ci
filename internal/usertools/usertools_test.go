package usertools

import (
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_authuser"
)

func Test_ConfirmHelperConst(t *testing.T) {
	// At no point should we change this value!
	assert.Equal(t, 0700, FilePermissions, "invalid change to FilePermissions constant")
	assert.Equal(t, 077, FileUmask, "invalid change to FileUmask constant")
}

func mockMissing(ctrl *gomock.Controller) *mock_authuser.MockAuthorized {
	m := mock_authuser.NewMockAuthorized(ctrl)
	m.EXPECT().BaseDir().Return("/does/not/exist").MaxTimes(1)
	m.EXPECT().BuildsDir().Return("/does/not/exist/builds").MaxTimes(1)
	m.EXPECT().CacheDir().Return("/does/not/exist/cache").MaxTimes(1)
	m.EXPECT().ScriptDir().Return("/does/not/exist/script").MaxTimes(1)
	return m
}

func mockPermissions(ctrl *gomock.Controller) *mock_authuser.MockAuthorized {
	m := mock_authuser.NewMockAuthorized(ctrl)
	m.EXPECT().BaseDir().Return("/var/tmp").MaxTimes(1)
	m.EXPECT().BuildsDir().Return("/var/tmp/builds").MaxTimes(1)
	m.EXPECT().CacheDir().Return("/var/tmp/cache").MaxTimes(1)
	m.EXPECT().ScriptDir().Return("/var/tmp/script").MaxTimes(1)
	return m
}

func Test_PreCleanupVerification(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tests := map[string]dirTests{
		"base directory does not exist": {
			au: mockMissing(ctrl),
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"permissions issues on base direcotry": {
			au: mockPermissions(ctrl),
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := PreCleanupVerification(tt.au)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

/*
func Test_VerifyDirectories(t *testing.T) {
	tests := map[string]dirTests{
		"a specified directory does not exist": {
			dirs: []string{"/var/tmp", "/directory/does/not/exist"},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "expected directory /directory/does/not/exist not found")
			},
		},
		"only valid (existing) directory specified": {
			dirs: []string{"/var/tmp"},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"no directories specified": {
			dirs: []string{},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := VerifyDirectories(tt.dirs)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}
*/
