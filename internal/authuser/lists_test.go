package authuser

import (
	"os/user"
	"runtime"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
)

type listsTests struct {
	auth     configure.Auth
	username string
	groups   []string

	assertError func(*testing.T, error)
}

func TestUserContext_validateWBLists(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	full := (buildMockFullCfg(ctrl)).Auth()
	min := (buildMockMinCfg(ctrl)).Auth()

	tests := map[string]listsTests{
		"empty configure.Auth options": {
			auth:     min,
			username: "user",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"defined in UWL": {
			auth:     full,
			username: "u1",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"defined in UWL + UBL": {
			auth:     full,
			username: "u4",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"defined in UBL": {
			auth:     full,
			username: "u3",
			assertError: func(t *testing.T, err error) {
				assert.Equal(t, "u3, is not in the user whitelist and is in the user blacklist", err.Error())
			},
		},
		"defined in GWL (match)": {
			auth:     full,
			username: "u5",
			groups:   []string{"g5"},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"undefined in GWL (nomatch)": {
			auth:     full,
			username: "u6",
			groups:   []string{"g6"},
			assertError: func(t *testing.T, err error) {
				assert.Equal(t, "a group whitelist exists, but u6 is not a member of any defined group", err.Error())
			},
		},
		"defined in GBL": {
			auth:     full,
			username: "u7",
			groups:   []string{"g7"},
			assertError: func(t *testing.T, err error) {
				assert.Equal(t, "u7, is not on the user whitelist and is in the group blacklist", err.Error())
			},
		},
		"defined in UWL + UBL + GWL + GBL": {
			auth:     full,
			username: "u8",
			groups:   []string{"g8"},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := validateWBLists(tt.auth, &user.User{Username: tt.username}, tt.groups)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func Test_validateShell(t *testing.T) {
	t.Run("Empty shell list", func(t *testing.T) {
		err := validateShell([]string{}, "1", "tester")
		assert.NoError(t, err)
	})

	shells := []string{"/bin/bash", "/bin/zsh", "/bin/nushell"}

	if runtime.GOOS == "darwin" {
		t.Run("Darwin - not supported", func(t *testing.T) {
			if err := validateShell(shells, "1", "tester"); (err != nil) != true {
				t.Errorf("validateShell() error = %v, wantErr %v", err, true)
			}
		})
	} else if runtime.GOOS == "linux" {
		type args struct {
			shells []string
		}
		tests := []struct {
			name    string
			UserUID string
			wantErr bool
		}{
			{
				name:    "bash",
				UserUID: "0",
				wantErr: false,
			}, {
				name:    "nologin",
				UserUID: "1",
				wantErr: true,
			}, {
				name:    "bad uid",
				UserUID: "abc",
				wantErr: true,
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				if err := validateShell(shells, tt.UserUID, tt.name); (err != nil) != tt.wantErr {
					t.Errorf("validateShell() error = %v, wantErr %v", err, tt.wantErr)
				}
			})
		}

	}
}
