package support_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser/support"
)

func TestOverride_Validator(t *testing.T) {
	tests := map[string]struct {
		over        support.RunAsOverride
		assertError func(*testing.T, error)
	}{
		"no payload values provided": {
			over: support.RunAsOverride{},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"valid payload": {
			over: support.RunAsOverride{
				Username: "ab12cd09",
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"invalid username": {
			over: support.RunAsOverride{
				Username: "$(invalid)",
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t,
					err,
					"Key: 'RunAsOverride.Username' Error:Field validation for 'Username' failed on the 'username' tag",
				)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := tt.over.Validator()

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}
