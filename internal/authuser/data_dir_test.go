/*
	Add LICENSE details
*/

package authuser

import (
	"testing"

	"gitlab.com/ecp-ci/hpc-executor/internal/authconfig"
	"gitlab.com/ecp-ci/hpc-executor/internal/envparser"
)

func TestValidUser_identifyDirectories(t *testing.T) {
	type fields struct {
		HomeDir  string
		UserName string
	}
	testFields := fields{
		HomeDir:  "/home/tester",
		UserName: "tester",
	}

	type want struct {
		baseDir   string
		buildsDir string
		cacheDir  string
	}
	type args struct {
		auth authconfig.Auth
		req  envparser.RequiredEnv
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    want
		wantErr bool
	}{
		{
			name:   "Missing UserName",
			fields: fields{},
			args: args{
				auth: authconfig.Auth{},
				req:  testRedEnv,
			},
			wantErr: true,
		}, {
			name:   "Home directory",
			fields: testFields,
			args: args{
				auth: homeDirValid.Auth,
				req:  testRedEnv,
			},
			want: want{
				baseDir:   "/home/tester/.hpc-executor",
				buildsDir: "/home/tester/.hpc-executor/builds",
				cacheDir:  "/home/tester/.hpc-executor/cache/abc42",
			},
			wantErr: false,
		}, {
			name:   "Undefined directory",
			fields: testFields,
			args: args{
				auth: undefinedDirInvalid.Auth,
				req:  testRedEnv,
			},
			want:    want{},
			wantErr: true,
		}, {
			name:   "DataDir directory",
			fields: testFields,
			args: args{
				auth: dataDirValid.Auth,
				req:  testRedEnv,
			},
			want: want{
				baseDir:   "/ecp/tester",
				buildsDir: "/ecp/tester/builds",
				cacheDir:  "/ecp/tester/cache/abc42",
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := &ValidUser{
				HomeDir:  tt.fields.HomeDir,
				Username: tt.fields.UserName,
			}
			if err := v.identifyDirectories(tt.args.auth, tt.args.req); (err != nil) != tt.wantErr {
				t.Errorf("ValidUser.identifyDirectories() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if v.BaseDir != tt.want.baseDir {
				t.Errorf("ValidUser.identifyDirectories() BaseDir = %v, want %v", v.BaseDir, tt.want.baseDir)
			} else if v.BuildsDir != tt.want.buildsDir {
				t.Errorf("ValidUser.identifyDirectories() BuildsDir = %v, want %v", v.BuildsDir, tt.want.buildsDir)
			} else if v.CacheDir != tt.want.cacheDir {
				t.Errorf("ValidUser.identifyDirectories() CacheDir = %v, want %v", v.CacheDir, tt.want.cacheDir)
			}
		})
	}
}
