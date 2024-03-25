package podman

import (
	"os"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/configure"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/envparser"
)

func Test_identifyEntrypoint(t *testing.T) {
	t.Run("default entrypoints", func(t *testing.T) {
		entrypoint := identifyEntrypoint([]string{})
		assert.Empty(t, entrypoint, "empty entrypoint")
	})

	t.Run("user-defined entrypoints", func(t *testing.T) {
		entrypoint := identifyEntrypoint([]string{
			"/bin/test",
			"--example",
			"one",
		})
		assert.Equal(t, ` --entrypoint '["/bin/test","--example","one"]'`, entrypoint)
	})
}

func Test_buildPodmanRun(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tmpAuthFile := t.TempDir() + "/auth.json"
	_ = os.WriteFile(tmpAuthFile, []byte{}, 0600)

	defEnv := envparser.ExecutorEnv{
		StatefulEnv: envparser.StatefulEnv{
			BuildsDir:           "/tmp/builds",
			CacheDir:            "/tmp/cache",
			ScriptDir:           "/tmp'script",
			RegistryCredentials: "ZXhhbXBsZS5jb20:dXNlcjpwYXNz,cmVnLmV4YW1wbGUuY29t:dGVzdDpwYXNz",
			PullPolicy:          "never",
		},
	}

	tests := map[string]podmanTests{
		"standard command": {
			env:   defEnv,
			image: "registry.example.com/test:latest",
			stage: "step_script",
			assertString: func(t *testing.T, s string) {
				assert.Contains(t, s, "registry.example.com/test:latest")
				assert.Contains(t, s, authOpt)
			},
		},
		"user auth file": {
			env:   defEnv,
			image: "registry.example.com/test:latest",
			stage: "step_script",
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
			stage: "step_script",
			gen: configure.General{
				Podman: configure.Podman{
					DisableContainerRemoval: true,
				},
			},
			assertString: func(t *testing.T, s string) {
				assert.NotContains(t, s, rmOpt)
			},
		},
		"image pull policy": {
			env:   defEnv,
			image: "registry.example.com/test:latest",
			stage: "get_sources",
			gen: configure.General{
				Podman: configure.Podman{
					RunnerPullPolicy: "always",
				},
			},
			assertString: func(t *testing.T, s string) {
				assert.Contains(t, s, pullOpt+" 'always'")
			},
		},
		"user volumes": {
			env:   defEnv,
			image: "registry.example.com/test:latest",
			stage: "step_script",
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
				assert.Contains(t, s, "--volume '/opt/test_1:/opt/test_1'")
				assert.Contains(t, s, "--volume '/opt/example:/opt/example:Z'")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			for k, v := range tt.targetEnv {
				t.Setenv(k, v)
			}

			got := buildPodmanRun(tt.gen, tt.env, tt.msg, tt.image, tt.options, tt.stage)

			if tt.assertString != nil {
				tt.assertString(t, got)
			}
		})
	}
}

func Test_imagePullOpt(t *testing.T) {
	tests := map[string]podmanTests{
		"if-not-present": {
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					PullPolicy: "if-not-present",
				},
			},
			stage: "step_script",
			assertString: func(t *testing.T, s string) {
				assert.Contains(t, s, pullOpt+" 'missing'")
			},
		},
		"nothing": {
			stage: "step_script",
			assertString: func(t *testing.T, s string) {
				assert.Empty(t, s)
			},
		},
		"runner always": {
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					PullPolicy: "if-not-present",
				},
			},
			gen: configure.General{
				Podman: configure.Podman{
					RunnerPullPolicy: "always",
				},
			},
			stage: "download_artifacts",
			assertString: func(t *testing.T, s string) {
				assert.Contains(t, s, pullOpt+" 'always'")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := imagePullOpt(tt.env, tt.gen, tt.stage)

			if tt.assertString != nil {
				tt.assertString(t, got)
			}
		})
	}
}

func Test_podmanApplication(t *testing.T) {
	tmpDir := t.TempDir()
	tests := map[string]podmanTests{
		"admin application": {
			gen: configure.General{
				Podman: configure.Podman{
					ApplicationPath: tmpDir + "/example/podman",
				},
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, s, tmpDir+"/example/podman")
			},
		},
		"admin path-only": {
			gen: configure.General{
				Podman: configure.Podman{
					ApplicationPath: tmpDir,
				},
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, s, tmpDir+"/podman")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := podmanApplication(tt.gen)

			if tt.assertString != nil {
				tt.assertString(t, got)
			}
		})
	}
}

func Test_buildOptions(t *testing.T) {
	tests := map[string]podmanTests{
		"prefer configured entrypoint": {
			stage: "step_script",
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
			stage: "get_sources",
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
			stage: "step_script",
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
