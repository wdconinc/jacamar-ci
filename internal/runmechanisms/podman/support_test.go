package podman

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/configure"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/logging"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_runmechanisms"
)

func Test_pullImages(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	msg := logging.NewMessenger()

	tests := map[string]podmanTests{
		"fail to pull runner image": {
			gen: configure.General{
				Podman: configure.Podman{
					ApplicationPath: "/usr/bin/podman",
					RunnerImage:     "test:latest",
					ArchiveFormat:   "none",
				},
			},
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					ScriptDir:           "/tmp/script/job",
					RegistryCredentials: "ZXhhbXBsZS5jb20:dXNlcjpwYXNz,cmVnLmV4YW1wbGUuY29t:dGVzdDpwYXNz",
				},
			},
			run: func() runmechanisms.Runner {
				m := mock_runmechanisms.NewMockRunner(ctrl)
				m.EXPECT().ReturnOutput("/usr/bin/podman pull '--authfile=/tmp/script/job/auth.json' 'test:latest'").Return("podman runner_image error", errors.New("error message"))
				return m
			}(),
			stage: glstages.PrepareScriptStr,
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "error message")
			},
		},
		"pull runner image": {
			gen: configure.General{
				Podman: configure.Podman{
					ApplicationPath: "/usr/bin/podman",
					RunnerImage:     "test:latest",
					ArchiveFormat:   "none",
				},
			},
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					ScriptDir:           "/tmp/script/job",
					RegistryCredentials: "ZXhhbXBsZS5jb20:dXNlcjpwYXNz,cmVnLmV4YW1wbGUuY29t:dGVzdDpwYXNz",
					ImageName:           "user:latest",
				},
			},
			run: func() runmechanisms.Runner {
				m := mock_runmechanisms.NewMockRunner(ctrl)
				m.EXPECT().ReturnOutput("/usr/bin/podman pull '--authfile=/tmp/script/job/auth.json' 'test:latest'").Return("podman success", nil)
				m.EXPECT().ReturnOutput("/usr/bin/podman pull '--authfile=/tmp/script/job/auth.json' 'user:latest'").Return("podman user_image error", errors.New("error message"))
				return m
			}(),
			stage: glstages.PrepareScriptStr,
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "error message")
			},
		},
		"pull user image": {
			gen: configure.General{
				Podman: configure.Podman{
					ApplicationPath: "/usr/bin/podman",
					ArchiveFormat:   "none",
				},
			},
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					ScriptDir:           "/tmp/script/job",
					RegistryCredentials: "ZXhhbXBsZS5jb20:dXNlcjpwYXNz,cmVnLmV4YW1wbGUuY29t:dGVzdDpwYXNz",
					ImageName:           "user:latest",
				},
			},
			run: func() runmechanisms.Runner {
				m := mock_runmechanisms.NewMockRunner(ctrl)
				m.EXPECT().ReturnOutput("/usr/bin/podman pull '--authfile=/tmp/script/job/auth.json' 'user:latest'").Return("podman user_image success", nil)
				return m
			}(),
			stage: glstages.PrepareScriptStr,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"never pull user image (shell)": {
			gen: configure.General{
				Executor: "shell",
				Podman: configure.Podman{
					ApplicationPath: "/usr/bin/podman",
				},
			},
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					ScriptDir:           "/tmp/script/job",
					RegistryCredentials: "ZXhhbXBsZS5jb20:dXNlcjpwYXNz,cmVnLmV4YW1wbGUuY29t:dGVzdDpwYXNz",
					ImageName:           "user:latest",
					PullPolicy:          "never",
				},
			},
			stage: glstages.PrepareScriptStr,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"user image present (shell)": {
			gen: configure.General{
				Executor: "shell",
				Podman: configure.Podman{
					ApplicationPath: "/usr/bin/podman",
				},
			},
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					ScriptDir:           "/tmp/script/job",
					RegistryCredentials: "ZXhhbXBsZS5jb20:dXNlcjpwYXNz,cmVnLmV4YW1wbGUuY29t:dGVzdDpwYXNz",
					ImageName:           "user:latest",
					PullPolicy:          "if-not-present",
				},
			},
			run: func() runmechanisms.Runner {
				m := mock_runmechanisms.NewMockRunner(ctrl)
				m.EXPECT().ReturnOutput("/usr/bin/podman image exists 'user:latest'").Return("", nil)
				return m
			}(),
			stage: glstages.PrepareExecStr,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"user image present (flux)": {
			gen: configure.General{
				Executor: "flux",
				Podman: configure.Podman{
					ApplicationPath: "/usr/bin/podman",
				},
			},
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					ScriptDir:           "/tmp/script/job",
					RegistryCredentials: "ZXhhbXBsZS5jb20:dXNlcjpwYXNz,cmVnLmV4YW1wbGUuY29t:dGVzdDpwYXNz",
					ImageName:           "user:latest",
					PullPolicy:          "if-not-present",
				},
			},
			run: func() runmechanisms.Runner {
				m := mock_runmechanisms.NewMockRunner(ctrl)
				m.EXPECT().ReturnOutput("/usr/bin/podman image exists 'user:latest'").Return("", nil)
				m.EXPECT().ReturnOutput("/usr/bin/podman save --quiet '--output=/tmp/script/job/image' '--format=docker-archive' 'user:latest'").Return("", nil)
				return m
			}(),
			stage: glstages.PrepareExecStr,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"custom pull args": {
			gen: configure.General{
				Podman: configure.Podman{
					ApplicationPath: "/usr/bin/podman",
					ArchiveFormat:   "none",
					PullOptions:     []string{"--cgroup-manager=cgroupfs"},
				},
			},
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					ScriptDir:           "/tmp/script/job",
					RegistryCredentials: "ZXhhbXBsZS5jb20:dXNlcjpwYXNz,cmVnLmV4YW1wbGUuY29t:dGVzdDpwYXNz",
				},
			},
			run: func() runmechanisms.Runner {
				m := mock_runmechanisms.NewMockRunner(ctrl)
				m.EXPECT().ReturnOutput("/usr/bin/podman pull '--authfile=/tmp/script/job/auth.json' '--cgroup-manager=cgroupfs' ").Return("podman error", errors.New("error message"))
				return m
			}(),
			stage: glstages.PrepareScriptStr,
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "error message")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := pullImages(tt.env, tt.gen, msg, tt.run, tt.stage)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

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

func Test_userImage(t *testing.T) {
	tests := map[string]podmanTests{
		"default image": {
			gen: configure.General{
				Podman: configure.Podman{
					DefaultImage:  "debian:latest",
					ArchiveFormat: "none",
				},
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, "debian:latest", s)
			},
		},
		"default image for shell": {
			gen: configure.General{
				Executor: "shell",
				Podman: configure.Podman{
					DefaultImage: "debian:latest",
				},
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, "debian:latest", s)
			},
		},
		"default image for flux": {
			gen: configure.General{
				Executor: "flux",
				Podman: configure.Podman{
					DefaultImage: "debian:latest",
				},
			},
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					ScriptDir: "/script",
				},
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, "docker-archive:/script/image", s)
			},
		},
		"user image": {
			gen: configure.General{
				Podman: configure.Podman{
					DefaultImage:  "debian:latest",
					ArchiveFormat: "none",
				},
			},
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					ImageName: "alpine:latest",
				},
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, "alpine:latest", s)
			},
		},
		"user image archived": {
			gen: configure.General{
				Podman: configure.Podman{
					DefaultImage:  "debian:latest",
					ArchiveFormat: "docker-archive",
				},
			},
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					ScriptDir: "/script",
					ImageName: "alpine:latest",
				},
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, "docker-archive:/script/image", s)
			},
		},
		"dir archive": {
			gen: configure.General{
				Podman: configure.Podman{
					DefaultImage:  "debian:latest",
					ArchiveFormat: "docker-dir",
				},
			},
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					ScriptDir: "/script",
					ImageName: "alpine:latest",
				},
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, "dir:/script/image", s)
			},
		},
		"prepare_exec": {
			gen: configure.General{
				Podman: configure.Podman{
					DefaultImage:  "debian:latest",
					ArchiveFormat: "docker-archive",
				},
			},
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					ScriptDir: "/script",
					ImageName: "alpine:latest",
				},
			},
			stage: glstages.PrepareExecStr,
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, "alpine:latest", s)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := userImage(tt.gen, tt.env, tt.stage)

			if tt.assertString != nil {
				tt.assertString(t, got)
			}
		})
	}
}
