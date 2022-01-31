package authuser_test

import (
	"errors"
	"os/user"
	"strconv"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/gitlabjwt"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_gitlabjwt"
	tst "gitlab.com/ecp-ci/jacamar-ci/tools/jacamar-testing"
)

func TestUserContext_ProcessFromState(t *testing.T) {
	usr, err := authuser.CurrentUser()
	assert.NoError(t, err, "error identifying current user")

	type args struct {
		usr *user.User
		s   envparser.StatefulEnv
	}
	tests := map[string]struct {
		u                 *authuser.UserContext
		args              args
		assertError       func(*testing.T, error)
		assertUserContext func(*testing.T, authuser.UserContext)
	}{
		"error encountered setting interface UID": {
			args: args{
				usr: &user.User{
					Uid: "uid",
					Gid: "gid",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"error encountered setting interface GID": {
			args: args{
				usr: &user.User{
					Uid: "1000",
					Gid: "gid",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"update context from established state": {
			args: args{
				usr: usr,
				s: envparser.StatefulEnv{
					Username:  usr.Username,
					BaseDir:   "/base",
					BuildsDir: "/base/builds",
					CacheDir:  "/base/cache",
					ScriptDir: "/base/script",
				},
			},
			assertError: tst.AssertNoError,
			assertUserContext: func(t *testing.T, u authuser.UserContext) {
				assert.NotNil(t, u)
				assert.Equal(t, usr.Username, u.Username)
				assert.Equal(t, "/base", u.BaseDir)
				assert.Equal(t, usr.Gid, strconv.Itoa(u.GID))
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			u, err := authuser.ProcessFromState(tt.args.usr, tt.args.s)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertUserContext != nil {
				tt.assertUserContext(t, u)
			}
		})
	}
}

func Test_CurrentUser(t *testing.T) {
	// At this time the CurrentUser function should simply defer to calling the
	// associated method in the user package. Enforce this until future changes may be made.
	sysUsr, sysErr := user.Current()
	usr, err := authuser.CurrentUser()

	assert.Equal(t, sysUsr, usr)
	assert.Equal(t, sysErr, err)
}

func TestVerifySetJWT(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	jwtError := mock_gitlabjwt.NewMockValidator(ctrl)
	jwtError.EXPECT().Parse().Return(gitlabjwt.Claims{}, errors.New("error message"))

	jwtSuccess := mock_gitlabjwt.NewMockValidator(ctrl)
	jwtSuccess.EXPECT().Parse().Return(gitlabjwt.Claims{
		JobID: "12345",
	}, nil)

	t.Run("jwt validation error observed", func(t *testing.T) {
		_, err := authuser.VerifySetJWT(jwtError)
		assert.EqualError(t, err, "unable to parse supplied CI_JOB_JWT: error message")
	})
	t.Run("jwt validation successful", func(t *testing.T) {
		got, err := authuser.VerifySetJWT(jwtSuccess)
		assert.NoError(t, err)
		assert.Equal(t, "12345", got.JobID)
	})
}

func TestEstablishValidators(t *testing.T) {
	// Testing validators is a goal within Pavilion, we should verify basic conditions here.

	type args struct {
		stage string
		opt   configure.Options
		env   envparser.ExecutorEnv
	}
	tests := map[string]struct {
		args             args
		assertValidators func(*testing.T, authuser.Validators)
		assertError      func(*testing.T, error)
	}{
		"observer gitlabjwt factory errors": {
			args: args{
				stage: "config_exec",
				opt: configure.Options{
					General: configure.General{
						TLSCAFile: t.TempDir() + "/missing.crt",
					},
				},
				env: envparser.ExecutorEnv{
					RequiredEnv: envparser.RequiredEnv{
						JobID:     "1",
						ServerURL: "https://gitlab.example.com/",
						CIJobJWT:  "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9.eyJoZWxsbyI6IndvbHJkIn0.sm0r7FOR-HZe3FhWcTnYq-ZiMMNRXY03fKH8w298WeE",
					},
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
				if err != nil {
					assert.Contains(t, err.Error(), "invalid TLS CA file supplied")
				}
			},
		},
		"standard validators, no runas": {
			args: args{
				stage: "config_exec",
				opt:   configure.Options{},
				env: envparser.ExecutorEnv{
					RequiredEnv: envparser.RequiredEnv{
						JobID:     "1",
						ServerURL: "https://gitlab.example.com/",
						CIJobJWT:  "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9.eyJoZWxsbyI6IndvbHJkIn0.sm0r7FOR-HZe3FhWcTnYq-ZiMMNRXY03fKH8w298WeE",
					},
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertValidators: func(t *testing.T, validators authuser.Validators) {
				assert.Nil(t, validators.RunAs, "RunAs validator")
				assert.NotNil(t, validators.JobJWT, "JWT validator")
			},
		},
		"error encountered creating RunAs validation": {
			args: args{
				opt: configure.Options{
					Auth: configure.Auth{
						RunAs: configure.RunAs{
							ValidationPlugin: "test",
						},
					},
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"cleanp_exec stateful with delay error": {
			args: args{
				stage: "cleanup_exec",
				env: envparser.ExecutorEnv{
					StatefulEnv: envparser.StatefulEnv{
						Username: "test",
					},
				},
				opt: configure.Options{
					Auth: configure.Auth{
						JWTExpDelay: "10mh",
					},
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "time: unknown unit \"mh\" in duration \"10mh\"")
			},
		},
		"archive_cache stateful without delay config": {
			args: args{
				stage: "archive_cache",
				env: envparser.ExecutorEnv{
					StatefulEnv: envparser.StatefulEnv{
						Username: "test",
					},
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := authuser.EstablishValidators(tt.args.stage, tt.args.opt, tt.args.env)

			if tt.assertValidators != nil {
				tt.assertValidators(t, got)
			}
			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}
