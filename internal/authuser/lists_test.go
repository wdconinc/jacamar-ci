/*
	Add LICENSE details
*/

package authuser

import (
	"os/user"
	"runtime"
	"testing"

	"gitlab.com/ecp-ci/hpc-executor/internal/authconfig"
)

func Test_validateShell(t *testing.T) {
	t.Run("Empty shell list", func(t *testing.T) {
		if err := validateShell([]string{}, "1", "tester"); (err != nil) != false {
			t.Errorf("validateShell() error = %v, wantErr %v", err, false)
		}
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
					t.Errorf("ValidUser.validateShell() error = %v, wantErr %v", err, tt.wantErr)
				}
			})
		}

	}
}

func TestValidUser_validateWBLists(t *testing.T) {
	emptylists := authconfig.Auth{}
	lists := authconfig.Auth{
		UserWhitelist:  []string{"u1", "u4"},
		UserBlacklist:  []string{"u3", "u4"},
		GroupWhitelist: []string{"u2", "u5"},
		GroupBlacklist: []string{"u7"},
	}

	type args struct {
		auth       authconfig.Auth
		usr        *user.User
		userGroups []string
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{"empty", args{emptylists, &user.User{Username: "u1"}, []string{}}, false},
		{"uwl", args{lists, &user.User{Username: "u1"}, []string{}}, false},
		{"uwl+ubl", args{lists, &user.User{Username: "u4"}, []string{}}, false},
		{"ubl", args{lists, &user.User{Username: "u3"}, []string{}}, true},
		{"gwl+match", args{lists, &user.User{Username: "u5"}, []string{"u5"}}, false},
		{"gwl+nomatch", args{lists, &user.User{Username: "u6"}, []string{"u6"}}, true},
		{"gbl+match", args{lists, &user.User{Username: "u7"}, []string{"u7"}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := validateWBLists(tt.args.auth, tt.args.usr, tt.args.userGroups); (err != nil) != tt.wantErr {
				t.Errorf("ValidUser.validateWBLists() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
