package utilities

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

const (
	regCreds = "ZXhhbXBsZS5jb20:dXNlcjpwYXNz,cmVnLmV4YW1wbGUuY29t:dGVzdDpwYXNz"
)

func Test_ParseRegistryCredentials(t *testing.T) {
	t.Run("missing credentials", func(t *testing.T) {
		_, err := ParseRegistryCredentials(envparser.ExecutorEnv{})
		assert.NoError(t, err)
	})

	t.Run("valid credentials", func(t *testing.T) {
		_, err := ParseRegistryCredentials(envparser.ExecutorEnv{
			StatefulEnv: envparser.StatefulEnv{
				RegistryCredentials: "ZXhhbXBsZS5jb20:dXNlcjpwYXNz,cmVnLmV4YW1wbGUuY29t:dGVzdDpwYXNz",
			},
		})
		assert.NoError(t, err)
	})

	t.Run("invalid pass", func(t *testing.T) {
		_, err := ParseRegistryCredentials(envparser.ExecutorEnv{
			StatefulEnv: envparser.StatefulEnv{
				RegistryCredentials: "ZXhhbXBsZS5jb20:pass",
			},
		})
		assert.Error(t, err)
	})

	t.Run("missing segment", func(t *testing.T) {
		_, err := ParseRegistryCredentials(envparser.ExecutorEnv{
			StatefulEnv: envparser.StatefulEnv{
				RegistryCredentials: "ZXhhbXBsZS5jb20:",
			},
		})
		assert.Error(t, err)
	})
}

func Test_authVariables(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	authUserEnv := "CH_IMAGE_USERNAME"
	authPassEnv := "CH_IMAGE_PASSWORD"

	tests := map[string]struct {
		image     string
		env       envparser.ExecutorEnv
		runnerImg bool

		tarEnv map[string]string

		assertError func(*testing.T, error)
		assertSlice func(*testing.T, []string)
	}{
		"credentials error": {
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					RegistryCredentials: "testing",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
			assertSlice: func(t *testing.T, s []string) {
				assert.Empty(t, s)
			},
		},
		"usable credentials, no match": {
			image: "registry.gitlab.com/ecp-ci/jacamar-ci/suse-builder:latest",
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					RegistryCredentials: regCreds,
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertSlice: func(t *testing.T, s []string) {
				assert.Empty(t, s)
			},
		},
		"usable credentials, matching": {
			image: "reg.example.com/test:latest",
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					RegistryCredentials: regCreds,
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertSlice: func(t *testing.T, s []string) {
				assert.Contains(t, s, fmt.Sprintf("%s='test'", authUserEnv))
				assert.Contains(t, s, fmt.Sprintf("%s='pass'", authPassEnv))
			},
		},
		"user provided credentials": {
			tarEnv: map[string]string{
				envkeys.UserEnvPrefix + authPassEnv: "password",
				envkeys.UserEnvPrefix + authUserEnv: "username",
			},
			image: "reg.example.com/test:latest",
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					RegistryCredentials: regCreds,
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertSlice: func(t *testing.T, s []string) {
				assert.Contains(t, s, fmt.Sprintf("%s='username'", authUserEnv))
				assert.Contains(t, s, fmt.Sprintf("%s='password'", authPassEnv))
			},
		},
		"user provided invalid credentials": {
			tarEnv: map[string]string{
				envkeys.UserEnvPrefix + authPassEnv: "password",
				envkeys.UserEnvPrefix + authUserEnv: "username\"",
			},
			image: "reg.example.com/test:latest",
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					RegistryCredentials: regCreds,
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertSlice: func(t *testing.T, s []string) {
				assert.Contains(t, s, fmt.Sprintf("%s=", authUserEnv))
				assert.Contains(t, s, fmt.Sprintf("%s='password'", authPassEnv))
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			for k, v := range tt.tarEnv {
				t.Setenv(k, v)
			}

			got, err := AuthVariables(tt.env, tt.image, authUserEnv, authPassEnv, tt.runnerImg)

			tt.assertError(t, err)
			if tt.assertSlice != nil {
				tt.assertSlice(t, got)
			}
		})
	}
}
