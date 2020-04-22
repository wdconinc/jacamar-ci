/*
	Add LICENSE details
*/

package usertools

import (
	"os"
	"os/user"
	"testing"

	"gitlab.com/ecp-ci/hpc-executor/internal/authuser"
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

func TestCreateDirectories(t *testing.T) {
	defer os.RemoveAll("/var/tmp/ecp")

	os.Mkdir("/var/tmp/badpermissions", 0706)
	defer os.RemoveAll("/var/tmp/badpermissions")

	tests := []struct {
		name    string
		args    authuser.ValidUser
		wantErr bool
	}{
		{
			name: "Undefined base",
			args: authuser.ValidUser{
				BaseDir:   "",
				BuildsDir: "/var/tmp/ecp/build",
				CacheDir:  "/var/tmp/ecp/cache",
				ScriptDir: "/var/tmp/ecp/script",
			},
			wantErr: true,
		}, {
			name: "Unused base",
			args: authuser.ValidUser{
				BaseDir:   "/var/tmp/ecp2",
				BuildsDir: "/var/tmp/ecp/build",
				CacheDir:  "/var/tmp/ecp/cache",
				ScriptDir: "/var/tmp/ecp/script",
			},
			wantErr: true,
		}, {
			name: "Incorrect permissions",
			args: authuser.ValidUser{
				BaseDir: "/var/tmp/badpermissions",
			},
			wantErr: true,
		}, {
			name: "Good directories",
			args: authuser.ValidUser{
				BaseDir:   "/var/tmp/ecp",
				BuildsDir: "/var/tmp/ecp/build",
				CacheDir:  "/var/tmp/ecp/cache",
				ScriptDir: "/var/tmp/ecp/script",
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := CreateDirectories(tt.args); (err != nil) != tt.wantErr {
				t.Errorf("CreateDirectories() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_verifyBaseUsed(t *testing.T) {
	tests := []struct {
		name    string
		args    authuser.ValidUser
		wantErr bool
	}{
		{
			name: "Base used",
			args: authuser.ValidUser{
				BaseDir:   "/ecp",
				BuildsDir: "/ecp/build",
				CacheDir:  "/ecp/cache",
				ScriptDir: "/ecp/script",
			},
			wantErr: false,
		}, {
			name: "Cache no base used",
			args: authuser.ValidUser{
				BaseDir:   "/ecp",
				BuildsDir: "/ecp/build",
				CacheDir:  "/cache",
				ScriptDir: "/ecp/script",
			},
			wantErr: true,
		},
		{
			name: "Build no base used",
			args: authuser.ValidUser{
				BaseDir:   "/ecp",
				BuildsDir: "/build",
				CacheDir:  "/ecp/cache",
				ScriptDir: "/ecp/script",
			},
			wantErr: true,
		}, {
			name: "Script no base used",
			args: authuser.ValidUser{
				BaseDir:   "/ecp",
				BuildsDir: "/ecp/build",
				CacheDir:  "/ecp/cache",
				ScriptDir: "/script",
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := verifyBaseUsed(tt.args); (err != nil) != tt.wantErr {
				t.Errorf("verifyBaseUsed() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
