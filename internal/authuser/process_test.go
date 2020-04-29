package authuser

import (
	"os/user"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.com/ecp-ci/hpc-executor/internal/configure"
	"gitlab.com/ecp-ci/hpc-executor/internal/envparser"
)

func Test_checkUserName(t *testing.T) {
	type args struct {
		in string
	}
	tests := []struct {
		name    string
		in      string
		wantErr bool
	}{
		{
			name:    "Letters only",
			in:      "abcxyz",
			wantErr: false,
		}, {
			name:    "Alphanumeric",
			in:      "ab12cd09",
			wantErr: false,
		}, {
			name:    "Underscore",
			in:      "user_name01",
			wantErr: false,
		}, {
			name:    "Bash",
			in:      "$(env)",
			wantErr: true,
		}, {
			name:    "Spaces",
			in:      "hello world",
			wantErr: true,
		}, {
			name:    "Newline char",
			in:      "\nTest",
			wantErr: true,
		}, {
			name:    "Blank",
			in:      "",
			wantErr: false,
		}, {
			name:    "Greater than 32 characters",
			in:      "abcdefghijklmnopqrstuvwxyz7890123",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := checkUserName(tt.in); (err != nil) != tt.wantErr {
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
				homeDir:     usr.HomeDir,
				uid:         usr.Uid,
				gid:         usr.Gid,
				username:    workingState.Username,
				requestUser: "",
				sharedGroup: "",
				baseDir:     workingState.BaseDir,
				buildsDir:   workingState.BuildsDir,
				cacheDir:    workingState.CacheDir,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := processFromState(tt.args.state)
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
		auth       configure.Auth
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
				auth:       homeDirValid,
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
				uid: tt.fields.UID,
				gid: tt.fields.GID,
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

func TestValidUser_validateCurrentUser(t *testing.T) {
	usr, _ := user.Current()
	v := &ValidUser{}
	t.Run("Current user lookup", func(t *testing.T) {
		err := v.validateCurrentUser()
		assert.Nil(t, err)
		// These are the only values assigned as part of this process
		assert.Equal(t, usr.Username, v.username, "Username assigned")
		assert.Equal(t, usr.HomeDir, v.homeDir, "HomeDir assigned")
		assert.Equal(t, usr.Uid, v.uid, "UID assigned")
		assert.Equal(t, usr.Gid, v.gid, "GID assigned")
	})
}
