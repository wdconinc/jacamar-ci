package podman

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/configure"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_logging"
)

func Test_buildPodmanRun(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tmpAuthFile := t.TempDir() + "/auth.json"
	_ = os.WriteFile(tmpAuthFile, []byte{}, 0600)

	stdMsg := mock_logging.NewMockMessenger(ctrl)
	stdMsg.EXPECT().Stdout(gomock.Eq("Podman run command: %s"), gomock.Any()).AnyTimes()

	defEnv := envparser.ExecutorEnv{
		StatefulEnv: envparser.StatefulEnv{
			BuildsDir:           "/tmp/builds",
			CacheDir:            "/tmp/cache",
			ScriptDir:           "/tmp/script",
			RegistryCredentials: "ZXhhbXBsZS5jb20:dXNlcjpwYXNz,cmVnLmV4YW1wbGUuY29t:dGVzdDpwYXNz",
			PullPolicy:          "never",
		},
	}

	tests := map[string]podmanTests{
		"standard command": {
			env:   defEnv,
			image: "registry.example.com/test:latest",
			stage: glstages.StepScriptStr,
			msg:   stdMsg,
			assertString: func(t *testing.T, s string) {
				assert.Contains(t, s, "registry.example.com/test:latest")
				assert.Contains(t, s, authOpt)
			},
		},
		"standard after_script command": {
			env:   defEnv,
			image: "registry.example.com/test:latest",
			stage: glstages.AfterScriptStr,
			assertString: func(t *testing.T, s string) {
				assert.Contains(t, s, "registry.example.com/test:latest")
				assert.Contains(t, s, authOpt)
			},
		},

		"user auth file": {
			env:   defEnv,
			image: "registry.example.com/test:latest",
			stage: glstages.StepScriptStr,
			msg:   stdMsg,
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + authFileKey: tmpAuthFile,
			},
			assertString: func(t *testing.T, s string) {
				assert.Contains(t, s, tmpAuthFile)
			},
		},
		"no rm options": {
			env:   defEnv,
			image: "registry.example.com/test:latest",
			stage: glstages.StepScriptStr,
			msg:   stdMsg,
			gen: configure.General{
				Podman: configure.Podman{
					DisableContainerRemoval: true,
				},
			},
			assertString: func(t *testing.T, s string) {
				assert.NotContains(t, s, rmOpt)
			},
		},

		"user volumes": {
			env:   defEnv,
			image: "registry.example.com/test:latest",
			stage: glstages.StepScriptStr,
			msg:   stdMsg,
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + "VOLUMES_0": "/opt/example:/opt/example:Z",
				envkeys.UserEnvPrefix + "VOLUMES_1": "/opt/test_1:/opt/test_1",
			},
			gen: configure.General{
				Podman: configure.Podman{
					UserVolumeVariable: "VOLUMES",
				},
			},
			assertString: func(t *testing.T, s string) {
				assert.Contains(t, s, "--volume=/opt/test_1:/opt/test_1")
				assert.Contains(t, s, "--volume=/opt/example:/opt/example:Z")
			},
		},
		"valid user defined hostname": {
			env:   defEnv,
			image: "registry.example.com/test:latest",
			stage: glstages.StepScriptStr,
			msg:   stdMsg,
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.JacamarHostname: "test",
			},
			assertString: func(t *testing.T, s string) {
				assert.Contains(t, s, "--hostname=test")
			},
		},
		"invalid user defined hostname": {
			env:   defEnv,
			image: "registry.example.com/test:latest",
			stage: glstages.StepScriptStr,
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.JacamarHostname: "!test",
			},
			msg: func() *mock_logging.MockMessenger {
				m := mock_logging.NewMockMessenger(ctrl)
				m.EXPECT().Warn(gomock.Eq("invalid hostname declared, verify JACAMAR_CI_HOSTNAME key (see: https://tools.ietf.org/html/rfc1123)"))
				m.EXPECT().Stdout(gomock.Eq("Podman run command: %s"), gomock.Any())
				return m
			}(),
			assertString: func(t *testing.T, s string) {
				assert.NotContains(t, s, "--hostname")
			},
		},
		"invalid user defined args": {
			env:   defEnv,
			image: "registry.example.com/test:latest",
			stage: glstages.StepScriptStr,
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.PodmanArgs: "--test='val",
			},
			msg: func() *mock_logging.MockMessenger {
				m := mock_logging.NewMockMessenger(ctrl)
				m.EXPECT().Warn(
					gomock.Eq("Error encountered parsing %s value: %s"),
					gomock.Eq(envkeys.PodmanArgs),
					gomock.Eq("EOF found when expecting closing quote"),
				)
				m.EXPECT().Stdout(gomock.Eq("Podman run command: %s"), gomock.Any())
				return m
			}(),
			assertString: func(t *testing.T, s string) {
				assert.NotContains(t, s, "--test")
			},
		},
		"valid user defined args": {
			env:   defEnv,
			image: "registry.example.com/test:latest",
			stage: glstages.StepScriptStr,
			msg:   stdMsg,
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.PodmanArgs: "--test \"val\"",
			},
			assertString: func(t *testing.T, s string) {
				assert.Contains(t, s, " '--test' 'val' ")
			},
		},
		"user defined args disabled": {
			env:   defEnv,
			image: "registry.example.com/test:latest",
			stage: glstages.StepScriptStr,
			msg:   stdMsg,
			gen: configure.General{
				Podman: configure.Podman{
					DisableUserArgs: true,
				},
			},
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.PodmanArgs: "--test \"val\"",
			},
			assertString: func(t *testing.T, s string) {
				assert.NotContains(t, s, " '--test' 'val' ")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			for k, v := range tt.targetEnv {
				t.Setenv(k, v)
			}

			got := buildPodmanRun(tt.gen, tt.env, tt.msg, tt.image, tt.stage)

			if tt.assertString != nil {
				tt.assertString(t, got)
			}
		})
	}
}

func Test_buildOptions(t *testing.T) {
	tests := map[string]podmanTests{
		"prefer configured entrypoint": {
			stage: glstages.StepScriptStr,
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					ImageEntryPoint: "/opt/script.bash,-l",
				},
			},
			gen: configure.General{
				Podman: configure.Podman{
					CustomOptions: []string{"--volume=/example"},
					CustomEntryPoint: []string{
						"/bin/bash",
						"-l",
						"-c",
					},
				},
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, s, `--volume=/example --entrypoint '["/bin/bash","-l","-c"]'`)
			},
		},
		"incorporate runner options": {
			stage: glstages.GetSourcesStr,
			gen: configure.General{
				Podman: configure.Podman{
					RunnerOptions: []string{"--volume=/example"},
					RunnerEntryPoint: []string{
						"/bin/bash",
						"-l",
						"-c",
					},
				},
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, s, `--volume=/example --entrypoint '["/bin/bash","-l","-c"]'`)
			},
		},
		"allow user entrypoint": {
			stage: glstages.StepScriptStr,
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					ImageEntryPoint: "/opt/script.bash",
				},
			},
			gen: configure.General{
				Podman: configure.Podman{
					CustomOptions: []string{"--volume=/example"},
				},
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, s, `--volume=/example --entrypoint '/opt/script.bash'`)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := buildOptions(tt.gen, tt.env, tt.stage)

			if tt.assertString != nil {
				tt.assertString(t, got)
			}
		})
	}
}
