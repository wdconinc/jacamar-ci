package envparser

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	jacamartst "gitlab.com/ecp-ci/jacamar-ci/tools/jacamar-testing"
)

func TestTrueEnvVar(t *testing.T) {
	tests := map[string]envTests{
		"Undefined TEST_TRUE_ENV_VAR env": {
			assertBoolean: func(t *testing.T, b bool) {
				assert.False(t, b)
			},
		},
		"Defined true TEST_TRUE_ENV_VAR env": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + "TEST_TRUE_ENV_VAR": "true",
			},
			assertBoolean: func(t *testing.T, b bool) {
				assert.True(t, b)
			},
		},
		"Defined 1 TEST_TRUE_ENV_VAR env": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + "TEST_TRUE_ENV_VAR": "1",
			},
			assertBoolean: func(t *testing.T, b bool) {
				assert.True(t, b)
			},
		},
		"Defined false TEST_TRUE_ENV_VAR env": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + "TEST_TRUE_ENV_VAR": "false",
			},
			assertBoolean: func(t *testing.T, b bool) {
				assert.False(t, b)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			jacamartst.SetEnv(tt.targetEnv)
			defer jacamartst.UnsetEnv(tt.targetEnv)

			got := TrueEnvVar(envkeys.UserEnvPrefix + "TEST_TRUE_ENV_VAR")

			if tt.assertBoolean != nil {
				tt.assertBoolean(t, got)
			}
		})
	}
}

func TestGitTrace(t *testing.T) {
	tests := map[string]envTests{
		"Undefined GIT_TRACE env": {
			assertBoolean: func(t *testing.T, b bool) {
				assert.False(t, b)
			},
		},
		"Defined true GIT_TRACE env": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.GitTrace: "true",
			},
			assertBoolean: func(t *testing.T, b bool) {
				assert.True(t, b)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			jacamartst.SetEnv(tt.targetEnv)
			defer jacamartst.UnsetEnv(tt.targetEnv)

			got := GitTrace()

			if tt.assertBoolean != nil {
				tt.assertBoolean(t, got)
			}
		})
	}
}

func Test_verifyJWTFormat(t *testing.T) {
	tests := map[string]envTests{
		// a present but blank CI_JOB_JWT should fail
		"Blank CI_JOB_JWT": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.CIJobJWT: "",
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "non-standard CI_JOB_JWT detected in environment, do not change this variable")
			},
		},
		// see https://datatracker.ietf.org/doc/html/rfc7519#appendix-A.1 for valid encrypted JWT format
		// gitlab jwts should be encoded and include header, payload, signature
		"Valid CI_JOB_JWT": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.CIJobJWT: validJWT,
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"Invalid CI_JOB_JWT": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.CIJobJWT: "{\"jti\": \"c82eeb0c-5c6f-4a33-abf5-4c474b92b558\"}",
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "non-standard CI_JOB_JWT detected in environment, do not change this variable")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			jacamartst.SetEnv(tt.targetEnv)
			defer jacamartst.UnsetEnv(tt.targetEnv)

			_, err := verifyJWTFormat()

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func TestValidRunnerVersion(t *testing.T) {
	tests := map[string]struct {
		targetEnv map[string]string
		major     int
		minor     int
		want      bool
	}{
		"no environment variable found": {
			want: false,
		},
		"matching versions": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.CIRunnerVer: "14.1.0",
			},
			major: 14,
			minor: 1,
			want:  true,
		},
		"outdated major version": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.CIRunnerVer: "14.1.0",
			},
			major: 15,
			minor: 0,
			want:  false,
		},
		"outdated minor version": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.CIRunnerVer: "15.5.5",
			},
			major: 15,
			minor: 10,
			want:  false,
		},
		"updated minor version": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.CIRunnerVer: "15.5.5",
			},
			major: 15,
			minor: 1,
			want:  true,
		},
		"correct with RC": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.CIRunnerVer: "14.1.0-RC1",
			},
			major: 13,
			minor: 0,
			want:  true,
		},
		"text string": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.CIRunnerVer: "some text",
			},
			major: 14,
			minor: 1,
			want:  false,
		},
		"correct with modified sha": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.CIRunnerVer: "14.4.1.abcd1234&",
			},
			major: 14,
			minor: 1,
			want:  true,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			jacamartst.SetEnv(tt.targetEnv)
			defer jacamartst.UnsetEnv(tt.targetEnv)

			if got := ValidRunnerVersion(tt.major, tt.minor); got != tt.want {
				t.Errorf("ValidRunnerVersion() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCustomBuildsDir(t *testing.T) {
	t.Run("no directory found", func(t *testing.T) {
		gotDir, gotFound, err := CustomBuildsDir()
		assert.Equal(t, "", gotDir)
		assert.False(t, gotFound)
		assert.NoError(t, err)
	})
	t.Run("found directory no error", func(t *testing.T) {
		_ = os.Setenv(envkeys.UserEnvPrefix+envkeys.CustomBuildsDir, "/example/working/dir")
		defer func() { _ = os.Unsetenv(envkeys.UserEnvPrefix + envkeys.CustomBuildsDir) }()

		gotDir, gotFound, err := CustomBuildsDir()
		assert.Equal(t, "/example/working/dir", gotDir)
		assert.True(t, gotFound)
		assert.NoError(t, err)
	})
	t.Run("found directory invalid", func(t *testing.T) {
		_ = os.Setenv(envkeys.UserEnvPrefix+envkeys.CustomBuildsDir, "invalid/$(dir)")
		defer func() { _ = os.Unsetenv(envkeys.UserEnvPrefix + envkeys.CustomBuildsDir) }()

		gotDir, gotFound, err := CustomBuildsDir()
		assert.Equal(t, "", gotDir)
		assert.True(t, gotFound)
		assert.EqualError(t, err, "invalid directory provided")
	})
}

func TestSchedulerLogDir(t *testing.T) {
	t.Run("no directory found", func(t *testing.T) {
		gotDir, gotFound, err := SchedulerLogDir()
		assert.Equal(t, "", gotDir)
		assert.False(t, gotFound)
		assert.NoError(t, err)
	})
	t.Run("found directory no error", func(t *testing.T) {
		_ = os.Setenv(envkeys.UserEnvPrefix+envkeys.CopySchedulerLogs, "/example/working/dir")
		defer func() { _ = os.Unsetenv(envkeys.UserEnvPrefix + envkeys.CopySchedulerLogs) }()

		gotDir, gotFound, err := SchedulerLogDir()
		assert.Equal(t, "/example/working/dir", gotDir)
		assert.True(t, gotFound)
		assert.NoError(t, err)
	})
	t.Run("found directory invalid", func(t *testing.T) {
		_ = os.Setenv(envkeys.UserEnvPrefix+envkeys.CopySchedulerLogs, "invalid/$(dir)")
		defer func() { _ = os.Unsetenv(envkeys.UserEnvPrefix + envkeys.CopySchedulerLogs) }()

		gotDir, gotFound, err := SchedulerLogDir()
		assert.Equal(t, "", gotDir)
		assert.True(t, gotFound)
		assert.EqualError(t, err, "invalid directory provided")
	})
}
