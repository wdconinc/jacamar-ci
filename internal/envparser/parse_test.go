package envparser

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

type envTests struct {
	targetEnv map[string]string
	stateReq  bool

	assertExecutorEnv func(*testing.T, ExecutorEnv)
	assertRequiredEnv func(*testing.T, *RequiredEnv)
	assertExitStatus  func(*testing.T, int, int)
	assertError       func(*testing.T, error)
}

func setEnv(m map[string]string) {
	for key, value := range m {
		os.Setenv(key, value)
	}
}

func unsetEnv(m map[string]string) {
	for key := range m {
		os.Unsetenv(key)
	}
}

func TestExitCodes(t *testing.T) {
	tests := map[string]envTests{
		"No exit status variables defined in environment": {
			assertExitStatus: func(t *testing.T, build, sys int) {
				assert.Equal(t, 1, build, "Default build failure exit code expected")
				assert.Equal(t, 2, sys, "Default system failure exit code expected")
			},
		},
		"Missing build exit code failure": {
			targetEnv: map[string]string{"SYSTEM_FAILURE_EXIT_CODE": "22"},
			assertExitStatus: func(t *testing.T, build, sys int) {
				assert.Equal(t, 1, build, "Default build failure exit code expected")
				assert.Equal(t, 22, sys)
			},
		},
		"Working environment, both build & system codes defined": {
			targetEnv: map[string]string{"BUILD_FAILURE_EXIT_CODE": "11", "SYSTEM_FAILURE_EXIT_CODE": "22"},
			assertExitStatus: func(t *testing.T, build, sys int) {
				assert.Equal(t, 11, build)
				assert.Equal(t, 22, sys)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			setEnv(tt.targetEnv)
			defer unsetEnv(tt.targetEnv)

			sys, build := ExitCodes()

			if tt.assertExitStatus != nil {
				tt.assertExitStatus(t, build, sys)
			}
		})
	}
}

func TestFetcher(t *testing.T) {
	tests := map[string]envTests{
		"Complete test environment provided (stateful + required variables)": {
			stateReq: true,
			targetEnv: map[string]string{
				UserEnvPrefix + "CI_CONCURRENT_PROJECT_ID": "0",
				UserEnvPrefix + "CI_PROJECT_PATH_SLUG":     "slug/test",
				UserEnvPrefix + "CI_RUNNER_SHORT_TOKEN":    "abc",
				UserEnvPrefix + "GITLAB_USER_LOGIN":        "test",
				UserEnvPrefix + "CI_COMMIT_DESCRIPTION":    "",
				UserEnvPrefix + "CI_JOB_ID":                "123",
				"TEST_PATH":                                "/usr/bin:/usr/sbin",
				UserEnvPrefix + "CI_PROJECT_VISIBILITY":    "private",
				"BUILD_FAILURE_EXIT_CODE":                  "1",
				StatefulEnvPrefix + "AUTH_USERNAME":        "tester",
				StatefulEnvPrefix + "BASE_DIR":             "/ci",
				StatefulEnvPrefix + "BUILDS_DIR":           "/ci/builds",
				StatefulEnvPrefix + "CACHE_DIR":            "/ci/cache",
				StatefulEnvPrefix + "SCRIPT_DIR":           "/ci/script",
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertExecutorEnv: func(t *testing.T, env ExecutorEnv) {
				expected := ExecutorEnv{
					RequiredEnv: RequiredEnv{
						ConcurrentID:     "0",
						ProjectSlug:      "slug/test",
						RunnerShortToken: "abc",
						UserLogin:        "test",
						JobID:            "123",
					},
					StatefulEnv: StatefulEnv{
						Username:  "tester",
						BaseDir:   "/ci",
						BuildsDir: "/ci/builds",
						CacheDir:  "/ci/cache",
						ScriptDir: "/ci/script",
					},
				}
				assert.Equal(t, expected, env)
			},
		},
		"Missing variables in CI environment": {
			stateReq:  false,
			targetEnv: map[string]string{},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "missing required variable CUSTOM_ENV_CI_CONCURRENT_PROJECT_ID, "+errSuffix)
			},
			assertExecutorEnv: func(t *testing.T, env ExecutorEnv) {
				assert.Equal(t, ExecutorEnv{}, env)
			},
		},
		"Missing stateful variables in CI environment": {
			stateReq: true,
			targetEnv: map[string]string{
				UserEnvPrefix + "CI_CONCURRENT_PROJECT_ID": "0",
				UserEnvPrefix + "CI_PROJECT_PATH_SLUG":     "slug/test",
				UserEnvPrefix + "CI_RUNNER_SHORT_TOKEN":    "abc",
				UserEnvPrefix + "GITLAB_USER_LOGIN":        "test",
				UserEnvPrefix + "CI_COMMIT_DESCRIPTION":    "",
				UserEnvPrefix + "CI_JOB_ID":                "123",
				"TEST_PATH":                                "/usr/bin:/usr/sbin",
				UserEnvPrefix + "CI_PROJECT_VISIBILITY":    "private",
				"BUILD_FAILURE_EXIT_CODE":                  "1",
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "missing stateful variable JACAMAR_CI_BASE_DIR, "+errSuffix)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			setEnv(tt.targetEnv)
			defer unsetEnv(tt.targetEnv)

			env, err := Fetcher(tt.stateReq)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertExecutorEnv != nil {
				tt.assertExecutorEnv(t, env)
			}
		})
	}
}

func TestRequiredEnv_keyVarMapping(t *testing.T) {
	tests := map[string]envTests{
		"Missing variables in the provided environment": {
			targetEnv: map[string]string{},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "missing required variable CUSTOM_ENV_CI_CONCURRENT_PROJECT_ID, "+errSuffix)
			},
		},
		"All required variables provided": {
			targetEnv: map[string]string{
				UserEnvPrefix + "CI_CONCURRENT_PROJECT_ID": "0",
				UserEnvPrefix + "CI_PROJECT_PATH_SLUG":     "slug/test",
				UserEnvPrefix + "CI_RUNNER_SHORT_TOKEN":    "abc",
				UserEnvPrefix + "GITLAB_USER_LOGIN":        "test",
				UserEnvPrefix + "CI_JOB_ID":                "123",
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertRequiredEnv: func(t *testing.T, r *RequiredEnv) {
				expected := RequiredEnv{
					ConcurrentID:     "0",
					ProjectSlug:      "slug/test",
					RunnerShortToken: "abc",
					UserLogin:        "test",
					JobID:            "123",
				}
				assert.Equal(t, expected, *r)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			r := &RequiredEnv{}
			err := r.keyVarMapping(tt.targetEnv)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertRequiredEnv != nil {
				tt.assertRequiredEnv(t, r)
			}
		})
	}
}
