package usertools

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_ConfirmHelperConst(t *testing.T) {
	// At no point should we change this value!
	assert.Equal(t, 0700, FilePermissions, "invalid change to FilePermissions constant")
	assert.Equal(t, 077, FileUmask, "invalid change to FileUmask constant")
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
