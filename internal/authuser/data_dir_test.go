package authuser

import (
	"testing"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

func TestUserContext_identifyDirectories(t *testing.T) {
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
		dir string
		req envparser.RequiredEnv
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
				dir: "",
				req: testRedEnv,
			},
			wantErr: true,
		}, {
			name:   "Home directory",
			fields: testFields,
			args: args{
				dir: "$HOME",
				req: testRedEnv,
			},
			want: want{
				baseDir:   "/home/tester/.jacamar-ci",
				buildsDir: "/home/tester/.jacamar-ci/builds",
				cacheDir:  "/home/tester/.jacamar-ci/cache/abc42",
			},
			wantErr: false,
		}, {
			name:   "Undefined directory",
			fields: testFields,
			args: args{
				dir: "",
				req: testRedEnv,
			},
			want:    want{},
			wantErr: true,
		}, {
			name:   "DataDir directory",
			fields: testFields,
			args: args{
				dir: "/ecp",
				req: testRedEnv,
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
			u := &UserContext{
				homeDir:  tt.fields.HomeDir,
				username: tt.fields.UserName,
			}
			if err := u.identifyDirectories(tt.args.dir, tt.args.req); (err != nil) != tt.wantErr {
				t.Errorf("UserContext.identifyDirectories() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if u.baseDir != tt.want.baseDir {
				t.Errorf("UserContext.identifyDirectories() BaseDir = %v, want %v", u.baseDir, tt.want.baseDir)
			} else if u.buildsDir != tt.want.buildsDir {
				t.Errorf("UserContext.identifyDirectories() BuildsDir = %v, want %v", u.buildsDir, tt.want.buildsDir)
			} else if u.cacheDir != tt.want.cacheDir {
				t.Errorf("UserContext.identifyDirectories() CacheDir = %v, want %v", u.cacheDir, tt.want.cacheDir)
			}
		})
	}
}
