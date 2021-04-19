package authuser

import (
	"os"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_configure"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/gitlabjwt"
)

type dirTest struct {
	buildEnv string
	cfg      configure.Configurer
	req      envparser.RequiredEnv
	user     *UserContext
	claims   gitlabjwt.Claims

	assertError       func(*testing.T, error)
	assertUserContext func(*testing.T, *UserContext)
}

func TestUserContext_identifyDirectories(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	cfgEmpty := mock_configure.NewMockConfigurer(ctrl)
	cfgEmpty.EXPECT().General().Return(configure.General{}).AnyTimes()
	cfgEmpty.EXPECT().Auth().Return(configure.Auth{}).AnyTimes()

	cfgHome := mock_configure.NewMockConfigurer(ctrl)
	cfgHome.EXPECT().General().Return(configure.General{
		DataDir: "$HOME",
	}).AnyTimes()
	cfgHome.EXPECT().Auth().Return(configure.Auth{}).AnyTimes()

	cfgHomeCustom := mock_configure.NewMockConfigurer(ctrl)
	cfgHomeCustom.EXPECT().General().Return(configure.General{
		DataDir:        "$HOME",
		CustomBuildDir: true,
	}).AnyTimes()
	cfgHomeCustom.EXPECT().Auth().Return(configure.Auth{}).AnyTimes()

	dirCI := mock_configure.NewMockConfigurer(ctrl)
	dirCI.EXPECT().General().Return(configure.General{
		DataDir: "/ci",
	}).AnyTimes()
	dirCI.EXPECT().Auth().Return(configure.Auth{
		RootDirCreation: true,
	}).AnyTimes()

	dirCICustom := mock_configure.NewMockConfigurer(ctrl)
	dirCICustom.EXPECT().General().Return(configure.General{
		DataDir:        "/ci",
		CustomBuildDir: true,
	}).AnyTimes()
	dirCICustom.EXPECT().Auth().Return(configure.Auth{}).AnyTimes()

	dirCICustomRoot := mock_configure.NewMockConfigurer(ctrl)
	dirCICustomRoot.EXPECT().General().Return(configure.General{
		DataDir:        "/ci",
		CustomBuildDir: true,
	}).AnyTimes()
	dirCICustomRoot.EXPECT().Auth().Return(configure.Auth{
		RootDirCreation: true,
	}).AnyTimes()

	dirVar := mock_configure.NewMockConfigurer(ctrl)
	dirVar.EXPECT().General().Return(configure.General{
		DataDir: "$TEST/something",
	}).AnyTimes()
	dirVar.EXPECT().Auth().Return(configure.Auth{}).AnyTimes()

	dirVarRoot := mock_configure.NewMockConfigurer(ctrl)
	dirVarRoot.EXPECT().General().Return(configure.General{
		DataDir: "$TEST/something",
	}).AnyTimes()
	dirVarRoot.EXPECT().Auth().Return(configure.Auth{
		RootDirCreation: true,
	}).AnyTimes()

	testContext := &UserContext{
		username: "user",
		homeDir:  "/home/user",
	}

	tests := map[string]dirTest{
		"undefined username in UserContext": {
			user: &UserContext{},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t, err,
					"incomplete user context detected, aborting build directory identification",
				)
			},
		},
		"undefined homedir in UserContext": {
			user: &UserContext{
				username: "user",
				homeDir:  "",
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t, err,
					"incomplete user context detected, aborting build directory identification",
				)
			},
		},
		"DataDir defined for user's home, no custom builds": {
			user:   testContext,
			cfg:    cfgHome,
			req:    testRedEnv,
			claims: testRedClaims,
			assertUserContext: func(t *testing.T, u *UserContext) {
				assert.Equal(
					t, "/home/user/.jacamar-ci", u.baseDir,
					"UserContext - baseDir",
				)
				assert.Equal(
					t, "/home/user/.jacamar-ci/builds/short/000", u.buildsDir,
					"UserContext - buildsDir",
				)
				assert.Equal(
					t, "/home/user/.jacamar-ci/cache", u.cacheDir,
					"UserContext - cacheDir",
				)
				assert.Equal(
					t, "/home/user/.jacamar-ci/scripts/short/000/group/project/123", u.scriptDir,
					"UserContext - scriptDir",
				)
			},
		},
		"DataDir defined for user's home, custom builds": {
			user:     testContext,
			cfg:      cfgHomeCustom,
			req:      testRedEnv,
			claims:   testRedClaims,
			buildEnv: "/custom/dir",
			assertUserContext: func(t *testing.T, u *UserContext) {
				assert.Equal(
					t, "/custom/dir/user/builds/short/000", u.buildsDir,
					"UserContext - buildsDir",
				)
			},
		},
		"DataDir defined for target directory, no custom builds": {
			user:   testContext,
			cfg:    dirCI,
			req:    testRedEnv,
			claims: testRedClaims,
			assertUserContext: func(t *testing.T, u *UserContext) {
				assert.Equal(
					t, "/ci/user", u.baseDir,
					"UserContext - baseDir",
				)
				assert.Equal(
					t, "/ci/user/builds/short/000", u.buildsDir,
					"UserContext - buildsDir",
				)
				assert.Equal(
					t, "/ci/user/cache", u.cacheDir, "UserContext - cacheDir")
				assert.Equal(
					t, "/ci/user/scripts/short/000/group/project/123", u.scriptDir,
					"UserContext - scriptDir",
				)
			},
		},
		"DataDir defined for target directory, custom builds": {
			user:     testContext,
			cfg:      dirCICustom,
			req:      testRedEnv,
			claims:   testRedClaims,
			buildEnv: "/custom/dir",
			assertUserContext: func(t *testing.T, u *UserContext) {
				assert.Equal(
					t, "/custom/dir/user/builds/short/000", u.buildsDir,
					"UserContext - buildsDir")
			},
		},
		"DataDir not defined in configuration": {
			user: testContext,
			cfg:  cfgEmpty,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t, err,
					"undefined 'data_dir' unsupported, please updated your configuration",
				)
			},
		},
		"Custom build directory enabled but not used": {
			user: testContext,
			cfg:  dirCICustom,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			req:    testRedEnv,
			claims: testRedClaims,
			assertUserContext: func(t *testing.T, u *UserContext) {
				assert.Equal(
					t, "/ci/user/builds/short/000", u.buildsDir,
					"UserContext - buildsDir",
				)
			},
		},
		"Shared cache directory enabled and dataDir correctly defined": {
			user:   testContext,
			cfg:    dirCI,
			req:    testRedEnv,
			claims: testRedClaims,
			assertUserContext: func(t *testing.T, u *UserContext) {
				assert.Equal(
					t, "/ci/user", u.baseDir,
					"UserContext - baseDir",
				)
				assert.Equal(
					t, "/ci/user/builds/short/000", u.buildsDir,
					"UserContext - buildsDir",
				)
				assert.Equal(
					t, "/ci/user/cache", u.cacheDir,
					"UserContext - cacheDir",
				)
				assert.Equal(
					t, "/ci/user/scripts/short/000/group/project/123", u.scriptDir,
					"UserContext - scriptDir",
				)
			},
		},
		"variable data directory found": {
			user:   testContext,
			cfg:    dirVar,
			req:    testRedEnv,
			claims: testRedClaims,
			assertUserContext: func(t *testing.T, u *UserContext) {
				assert.Equal(
					t, "$TEST/something/user", u.baseDir,
					"UserContext - baseDir",
				)
			},
		},
		"variable data directory found with root creation": {
			user:   testContext,
			cfg:    dirVarRoot,
			req:    testRedEnv,
			claims: testRedClaims,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unsupported configuration, root_dir_creation cannot be used with variable builds")
			},
		},
		"custom build directory with root creation": {
			user:   testContext,
			cfg:    dirCICustomRoot,
			req:    testRedEnv,
			claims: testRedClaims,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unsupported configuration, root_dir_creation cannot be used with custom builds")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if tt.buildEnv != "" {
				os.Setenv("CUSTOM_ENV_CUSTOM_CI_BUILDS_DIR", tt.buildEnv)
				defer os.Unsetenv("CUSTOM_ENV_CUSTOM_CI_BUILDS_DIR")
			}

			tt.user.jwt = tt.claims

			err := tt.user.identifyDirectories(tt.cfg, tt.req)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertUserContext != nil {
				tt.assertUserContext(t, tt.user)
			}
		})
	}
}
