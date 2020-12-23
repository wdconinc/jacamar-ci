package validation

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser/support"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/gitlabjwt"
	tst "gitlab.com/ecp-ci/jacamar-ci/tools/jacamar-testing"
)

var testJWT gitlabjwt.Claims

type runasTests struct {
	auth        configure.Auth
	jwtClaims   gitlabjwt.Claims
	curUsername string

	assertError         func(*testing.T, error)
	assertRunAsOverride func(*testing.T, support.RunAsOverride)
}

func Test_runasEnv(t *testing.T) {
	t.Run("all initializer value should translate to environment variables", func(t *testing.T) {
		i := runAsCfg{
			targetUser: "targetUser",
		}.create(testJWT, "currentUser")

		got := runasEnv(i)
		assert.Equal(t, []string{
			"RUNAS_TARGET_USER=targetUser",
			"RUNAS_CURRENT_USER=currentUser",
			"JWT_JOB_ID=jobID",
			"JWT_NAMESPACE_ID=namespaceID",
			"JWT_PIPELINE_ID=pipelineID",
			"JWT_PROJECT_ID=projectID",
			"JWT_PROJECT_PATH=project/path",
			"JWT_USER_EMAIL=user@example.com",
			"JWT_USER_ID=userID",
			"JWT_USER_LOGIN=user",
		}, got)
	})
}

func Test_runasScript_Execute(t *testing.T) {
	testScript, _ := filepath.Abs("../../../test/scripts/unit/runas.bash")

	testEnv := map[string]string{
		envparser.UserEnvPrefix + "RUNAS_USER":   "pass",
		envparser.UserEnvPrefix + "RUNAS_TARGET": "target",
		envparser.UserEnvPrefix + "RUNAS_RANDOM": "random",
	}
	tst.SetEnv(testEnv)
	defer tst.UnsetEnv(testEnv)

	tests := map[string]runasTests{
		"passing, valid script user + target": {
			auth: configure.Auth{
				RunAs: configure.RunAs{
					ValidationScript: testScript,
					RunAsVariable:    "RUNAS_USER",
				},
			},
			curUsername: "user",
			assertError: tst.AssertNoError,
			assertRunAsOverride: func(t *testing.T, over support.RunAsOverride) {
				assert.Equal(t, "pass", over.Username)
				assert.Equal(t, "", over.SharedGroup)
			},
		},
		"no current user specified": {
			auth: configure.Auth{
				RunAs: configure.RunAs{
					ValidationScript: testScript,
					RunAsVariable:    "RUNAS_TARGET",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t,
					err,
					"unexpected system error encountered, no current user can be identified",
				)
			},
		},
		"passing, valid user only": {
			auth: configure.Auth{
				RunAs: configure.RunAs{
					ValidationScript: testScript,
				},
			},
			curUsername: "gitlab",
			assertError: tst.AssertNoError,
			assertRunAsOverride: func(t *testing.T, over support.RunAsOverride) {
				assert.Equal(t, "new", over.Username)
				assert.Equal(t, "", over.SharedGroup)
			},
		},
		"failing, invalid user + target": {
			auth: configure.Auth{
				RunAs: configure.RunAs{
					ValidationScript: testScript,
					RunAsVariable:    "RUNAS_RANDOM",
				},
			},
			curUsername: "bad",
			assertError: tst.AssertError,
		},
		"failing, unable to unmarshall json returned": {
			auth: configure.Auth{
				RunAs: configure.RunAs{
					ValidationScript: testScript,
				},
			},
			curUsername: "json",
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t,
					err,
					"invalid JSON returned by validate auth script, please contact your administrator",
				)
			},
		},
		"passing, shared group provided": {
			auth: configure.Auth{
				RunAs: configure.RunAs{
					ValidationScript: testScript,
				},
			},
			curUsername: "shared",
			assertError: tst.AssertNoError,
			assertRunAsOverride: func(t *testing.T, over support.RunAsOverride) {
				assert.Equal(t, "new", over.Username)
				assert.Equal(t, "test", over.SharedGroup)
			},
		},
		"correct sha256, no payload or target username provided": {
			auth: configure.Auth{
				RunAs: configure.RunAs{
					ValidationScript: testScript,
					SHA256:           "286c8d231255e78db17438cfb32f4c08e9f7a63a5edd5d5b27d7a6e8754e4e25",
				},
			},
			curUsername: "none",
			assertError: tst.AssertNoError,
			assertRunAsOverride: func(t *testing.T, over support.RunAsOverride) {
				assert.Equal(t, "none", over.Username)
			},
		},
		"incorrect sha256 encountered for file": {
			auth: configure.Auth{
				RunAs: configure.RunAs{
					ValidationScript: testScript,
					SHA256:           "123456",
				},
			},
			curUsername: "user",
			assertError: tst.AssertError,
		},
		"federation enabled and username declared in auth": {
			auth: configure.Auth{
				RunAs: configure.RunAs{
					ValidationScript: testScript,
					Federated:        true,
				},
			},
			curUsername: "not_a_user",
			jwtClaims: gitlabjwt.Claims{
				FedUserName: "gitlab",
				AuthToken:   "t0k3n",
			},
			assertError: tst.AssertNoError,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			rs, err := NewRunAs(tt.auth)
			assert.NoError(t, err)

			got, err := rs.Execute(tt.jwtClaims, tt.curUsername)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertRunAsOverride != nil {
				tt.assertRunAsOverride(t, got)
			}
		})
	}
}

func Test_finalizeOverride(t *testing.T) {
	type args struct {
		initializer support.RunAsInit
		over        support.RunAsOverride
		curUsername string
	}
	tests := map[string]struct {
		args    args
		want    support.RunAsOverride
		wantErr bool
	}{
		"override username present": {
			args: args{
				over: support.RunAsOverride{
					Username: "good_user",
				},
			},
			want: support.RunAsOverride{
				Username: "good_user",
			},
		},
		"invalid username provided in override": {
			args: args{
				over: support.RunAsOverride{
					Username: "$(user)",
				},
			},
			wantErr: true,
		},
		"no override, use current user": {
			args: args{
				curUsername: "current",
			},
			want: support.RunAsOverride{
				Username: "current",
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := finalizeOverride(tt.args.initializer, tt.args.over, tt.args.curUsername)

			if (err != nil) != tt.wantErr {
				t.Errorf("finalizeOverride() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("finalizeOverride() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func init() {
	testJWT = gitlabjwt.Claims{
		JobID:       "jobID",
		NamespaceID: "namespaceID",
		PipelineID:  "pipelineID",
		ProjectID:   "projectID",
		ProjectPath: "project/path",
		UserEmail:   "user@example.com",
		UserID:      "userID",
		UserLogin:   "user",
	}
}
