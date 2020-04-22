/*
	Add LICENSE details
*/

package authuser

import (
	"os/user"
	"reflect"
	"testing"

	"gitlab.com/ecp-ci/hpc-executor/internal/authconfig"
	"gitlab.com/ecp-ci/hpc-executor/internal/envparser"
)

// checkError checks and reports error in test file.
func checkError(t *testing.T, e error) {
	if e != nil {
		t.Errorf("test infrastructure error encountered: %w", e)
	}
}

var testRedEnv envparser.RequiredEnv
var homeDirValid, dataDirValid, undefinedDirInvalid authconfig.Options

func init() {
	homeDirValid = authconfig.Options{
		Auth: authconfig.Auth{
			Enabled:        true,
			DataDir:        "$HOME",
			UserWhitelist:  []string{"u1", "u4"},
			UserBlacklist:  []string{"u3", "u4"},
			GroupWhitelist: []string{"u2", "u5"},
			GroupBlacklist: []string{"u7"},
		},
	}

	dataDirValid = authconfig.Options{
		Auth: authconfig.Auth{
			Enabled: true,
			DataDir: "/ecp",
		},
	}

	undefinedDirInvalid = authconfig.Options{
		Auth: authconfig.Auth{
			Enabled: true,
			DataDir: "",
		},
	}

	testRedEnv = envparser.RequiredEnv{
		ConcurrentID:     "0",
		ProjectSlug:      "group/project",
		RunnerShortToken: "abc42",
		UserLogin:        "tester",
		JobID:            "123",
	}
}

func Test_checkUserName(t *testing.T) {
	type args struct {
		in string
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{"Letters only", args{"abcxyz"}, false},
		{"Alphanumeric", args{"ab12cd09"}, false},
		{"Underscore", args{"user_name01"}, false},
		{"Bash", args{"$(env)"}, true},
		{"Spaces", args{"hello world"}, true},
		{"Newline char", args{"\nTest"}, true},
		{"Blank", args{""}, false},
		{"Greater than 32 characters", args{"abcdefghijklmnopqrstuvwxyz7890123"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := checkUserName(tt.args.in); (err != nil) != tt.wantErr {
				t.Errorf("checkUserName() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestProcessFromState(t *testing.T) {
	usr, err := user.Current()
	checkError(t, err)

	workingState := envparser.StatefulEnv{
		Username:  usr.Username,
		BaseDir:   "/ecp",
		BuildsDir: "/ecp/builds",
		CacheDir:  "/ecp/cache",
	}

	type args struct {
		state envparser.StatefulEnv
	}
	tests := []struct {
		name    string
		args    args
		want    ValidUser
		wantErr bool
	}{
		{
			name: "Invalid user",
			args: args{
				state: envparser.StatefulEnv{
					Username: "invalid user",
				},
			},
			want:    ValidUser{},
			wantErr: true,
		}, {
			name: "Valid return",
			args: args{
				state: workingState,
			},
			want: ValidUser{
				HomeDir:     usr.HomeDir,
				UID:         usr.Uid,
				GID:         usr.Gid,
				Username:    workingState.Username,
				RequestUser: "",
				SharedGroup: "",
				BaseDir:     workingState.BaseDir,
				BuildsDir:   workingState.BuildsDir,
				CacheDir:    workingState.CacheDir,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ProcessFromState(tt.args.state)
			if (err != nil) != tt.wantErr {
				t.Errorf("ProcessFromState() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ProcessFromState() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidUser_checkLists(t *testing.T) {
	type args struct {
		gitlabUser string
		auth       authconfig.Auth
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "Invalid user lookup",
			args: args{
				gitlabUser: "invalid user",
				auth:       homeDirValid.Auth,
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := &ValidUser{}
			if err := v.checkLists(tt.args.auth, tt.args.gitlabUser); (err != nil) != tt.wantErr {
				t.Errorf("ValidUser.checkLists() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidUser_IntegerID(t *testing.T) {
	type fields struct {
		UID string
		GID string
	}
	tests := []struct {
		name    string
		fields  fields
		want    int
		want1   int
		wantErr bool
	}{
		{
			name:    "Valid integers",
			fields:  fields{"100", "200"},
			want:    100,
			want1:   200,
			wantErr: false,
		}, {
			name:    "Invalid UID",
			fields:  fields{"a", "200"},
			want:    -1,
			want1:   -1,
			wantErr: true,
		}, {
			name:    "Invalid GID",
			fields:  fields{"100", "a"},
			want:    -1,
			want1:   -1,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := &ValidUser{
				UID: tt.fields.UID,
				GID: tt.fields.GID,
			}
			got, got1, err := v.IntegerID()
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidUser.IntegerID() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ValidUser.IntegerID() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("ValidUser.IntegerID() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}
