package authuser

import (
	"errors"
	"io/ioutil"
	"os/user"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/gitlabjwt"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_configure"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_gitlabjwt"
)

var testRedEnv envparser.RequiredEnv
var testRedClaims gitlabjwt.Claims
var currentUsr *user.User

func buildMockFullCfg(ctrl *gomock.Controller) *mock_configure.MockConfigurer {
	m := mock_configure.NewMockConfigurer(ctrl)
	m.EXPECT().Auth().Return(configure.Auth{
		UserAllowlist:  []string{"u1", "u4", "u8"},
		UserBlocklist:  []string{"u3", "u4", "u8"},
		GroupAllowlist: []string{"g2", "g5", "g8"},
		GroupBlocklist: []string{"g7", "g8"},
	}).AnyTimes()
	m.EXPECT().General().Return(configure.General{
		DataDir: "/ci",
	}).AnyTimes()

	return m
}

func buildMockPreListsCfg(ctrl *gomock.Controller) *mock_configure.MockConfigurer {
	m := mock_configure.NewMockConfigurer(ctrl)
	m.EXPECT().Auth().Return(configure.Auth{
		ListsPreValidation: true,
		UserAllowlist:      []string{"u1", "u4", "u8"},
		UserBlocklist:      []string{"u3", "u4", "u8"},
		GroupAllowlist:     []string{"g2", "g5", "g8"},
		GroupBlocklist:     []string{"g7", "g8"},
	}).AnyTimes()
	m.EXPECT().General().Return(configure.General{
		DataDir: "/ci",
	}).AnyTimes()

	return m
}

func buildMockMinCfg(ctrl *gomock.Controller) *mock_configure.MockConfigurer {
	m := mock_configure.NewMockConfigurer(ctrl)
	m.EXPECT().Auth().Return(configure.Auth{
		Downscope: "setuid",
	}).AnyTimes()
	m.EXPECT().General().Return(configure.General{
		DataDir: "/ci",
	}).AnyTimes()

	return m
}

func buildMockClaimsCurrent(ctrl *gomock.Controller) *mock_gitlabjwt.MockValidator {
	m := mock_gitlabjwt.NewMockValidator(ctrl)
	m.EXPECT().Parse().Return(gitlabjwt.Claims{
		UserLogin:   currentUsr.Username,
		ProjectPath: "group/project",
	}, nil).AnyTimes()
	return m
}

func buildMockClaimsError(ctrl *gomock.Controller) *mock_gitlabjwt.MockValidator {
	m := mock_gitlabjwt.NewMockValidator(ctrl)
	m.EXPECT().Parse().Return(gitlabjwt.Claims{}, errors.New("error message")).AnyTimes()
	return m
}

func buildMissDirCfg(ctrl *gomock.Controller) *mock_configure.MockConfigurer {
	m := mock_configure.NewMockConfigurer(ctrl)
	m.EXPECT().Auth().Return(configure.Auth{}).AnyTimes()
	m.EXPECT().General().Return(configure.General{}).AnyTimes()

	return m
}

func Test_Authorized_Interface(t *testing.T) {
	u := UserContext{
		username:      "username",
		homeDir:       "homeDir",
		uid:           "1000",
		iUid:          1000,
		gid:           "2000",
		iGid:          2000,
		groups:        []uint32{1001, 42},
		baseDir:       "baseDir",
		buildsDir:     "buildsDir",
		cacheDir:      "cacheDir",
		scriptDir:     "scriptDir",
		gitlabAccount: "gitlab_account",
		jwt: gitlabjwt.Claims{
			ProjectPath: "group/project",
		},
	}

	assert.Equal(t, "username", u.Username(), "Username()")
	assert.Equal(t, "homeDir", u.HomeDir(), "HomeDir()")
	assert.Equal(t, "baseDir", u.BaseDir(), "BaseDir()")
	assert.Equal(t, "buildsDir", u.BuildsDir(), "BuildsDir()")
	assert.Equal(t, "cacheDir", u.CacheDir(), "CacheDir()")
	assert.Equal(t, "scriptDir", u.ScriptDir(), "ScriptDir()")
	assert.Equal(t, envparser.StatefulEnv{
		BaseDir:     "baseDir",
		BuildsDir:   "buildsDir",
		CacheDir:    "cacheDir",
		ScriptDir:   "scriptDir",
		Username:    "username",
		ProjectPath: "group/project",
	}, u.BuildState(), "BuildState()")
	assert.Equal(t, "Running as username UID: 1000 GID: 2000\n", u.PrepareNotification(), "PrepareNotification()")
	assert.False(t, u.SharedBuildsDir(), "shared builds directory should always remain false")
	assert.Equal(t, "gitlab_account", u.GitLabAccount(), "GitLabAccount()")
	assert.Equal(t, []uint32{1001, 42}, u.Groups(), "Groups()")
	iUid, iGid := u.IntegerID()
	assert.Equal(t, 1000, iUid)
	assert.Equal(t, 2000, iGid)
	assert.Equal(t, gitlabjwt.Claims{
		ProjectPath: "group/project",
	}, u.JobJWT())
}

func Test_CurrentUser(t *testing.T) {
	// At this time the CurrentUser function should simply defer to calling the
	// associated method in the user package. Enforce this until future changes may be made.
	sysUsr, sysErr := user.Current()
	usr, err := CurrentUser()

	assert.Equal(t, sysUsr, usr)
	assert.Equal(t, sysErr, err)
}

func TestNewAuthorizedUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ll := logrus.New()
	ll.Out = ioutil.Discard
	sysLog := logrus.NewEntry(ll)

	runAsPlugin := mock_configure.NewMockConfigurer(ctrl)
	runAsPlugin.EXPECT().Auth().Return(configure.Auth{
		RunAs: configure.RunAs{
			ValidationPlugin: "/some/plugin/file.so",
		},
	}).AnyTimes()

	tests := map[string]processTests{
		"invalid user provided to process from state": {
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					Username: "something_random_123",
				},
			},
			mockEstValid: func(configurer configure.Configurer, env envparser.ExecutorEnv) (validators, error) {
				return validators{
					runAs:  nil,
					jobJWT: buildMockClaimsCurrent(ctrl),
				}, nil
			},
			authFlow: true,
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"valid current user provided, processed from state": {
			env: envparser.ExecutorEnv{
				// Note, we trust that the envparser will enforce required
				// stateful variables, thus we don't bother to verify they exist.
				StatefulEnv: envparser.StatefulEnv{
					Username: currentUsr.Username,
					BaseDir:  "/base/dir",
				},
			},
			authFlow: true,
			mockEstValid: func(configurer configure.Configurer, env envparser.ExecutorEnv) (validators, error) {
				return validators{
					runAs:  nil,
					jobJWT: buildMockClaimsCurrent(ctrl),
				}, nil
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertAuthorized: func(t *testing.T, auth Authorized) {
				assert.Equal(t, currentUsr.Username, auth.Username())
				assert.Equal(t, "/base/dir", auth.BaseDir())
				assert.Equal(t, "", auth.ScriptDir())
			},
		},
		"invalid process flow, no valid job jwt provided": {
			env:      envparser.ExecutorEnv{},
			cfg:      buildMissDirCfg(ctrl),
			authFlow: true,
			mockEstValid: func(configurer configure.Configurer, env envparser.ExecutorEnv) (validators, error) {
				return validators{
					runAs:  nil,
					jobJWT: buildMockClaimsError(ctrl),
				}, nil
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unable to parse supplied CI_JOB_JWT: error message")
			},
		},
		"produce error when plugin used": {
			env:          envparser.ExecutorEnv{},
			cfg:          runAsPlugin,
			mockEstValid: establishValidators,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "failed to establish RunAs validator: plugin support has been removed from Jacamar, please migrate to validation_script")
			},
		},
		// There could be efforts here to improve authuser wide package testing;
		// however, you will need to slightly refactor how the validators
		// are identified in order to mock at this level. Core workflows and requirements
		// should be tested at a runtime level with Pavilion.
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if tt.mockEstValid != nil {
				estValid = tt.mockEstValid
			}

			got, err := NewAuthorizedUser(tt.cfg, tt.env, sysLog, tt.authFlow)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertAuthorized != nil {
				tt.assertAuthorized(t, got)
			}
		})
	}
}

func init() {
	testRedEnv = envparser.RequiredEnv{
		ConcurrentID: "0",
		JobID:        "123",
		RunnerShort:  "short",
	}
	testRedClaims = gitlabjwt.Claims{
		ProjectPath: "group/project",
		UserLogin:   "tester",
	}
	currentUsr, _ = user.Current()
}
