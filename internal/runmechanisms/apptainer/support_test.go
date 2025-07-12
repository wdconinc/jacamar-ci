package apptainer

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_logging"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_runmechanisms"
)

func Test_pullImages(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tests := map[string]appTests{
		"never policy": {
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					PullPolicy: "never",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"pull with user env": {
			tarEnv: map[string]string{
				envkeys.UserEnvPrefix + authUserEnv: "user",
				envkeys.UserEnvPrefix + authPassEnv: "pass",
			},
			gen: configure.General{
				Apptainer: configure.Apptainer{
					ApplicationPath: "/usr/bin/apptainer",
				},
			},
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					ImageName:  "docker://image:latest",
					PullPolicy: "always",
				},
			},
			run: func() *mock_runmechanisms.MockRunner {
				m := mock_runmechanisms.NewMockRunner(ctrl)
				m.EXPECT().PipeOutput("APPTAINER_DOCKER_PASSWORD='pass' APPTAINER_DOCKER_USERNAME='user' '/usr/bin/apptainer' 'pull' '-F' '/image.sif' 'docker://image:latest'")
				return m
			}(),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"bad registry credentials": {
			gen: configure.General{
				Apptainer: configure.Apptainer{
					ApplicationPath: "/usr/bin/apptainer",
				},
			},
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					RegistryCredentials: "token...",
					ImageName:           "docker://image:latest",
				},
			},
			msg: func() *mock_logging.MockMessenger {
				m := mock_logging.NewMockMessenger(ctrl)
				m.EXPECT().Warn("Unable to establish auth variables: %s", gomock.Any())
				return m
			}(),
			run: func() *mock_runmechanisms.MockRunner {
				m := mock_runmechanisms.NewMockRunner(ctrl)
				m.EXPECT().PipeOutput("'/usr/bin/apptainer' 'pull' '/image.sif' 'docker://image:latest'")
				return m
			}(),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"docker://": {
			gen: configure.General{
				Apptainer: configure.Apptainer{
					ApplicationPath: "/usr/bin/apptainer",
				},
			},
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					ImageName:  "image:latest",
					PullPolicy: "always",
				},
			},
			run: func() *mock_runmechanisms.MockRunner {
				m := mock_runmechanisms.NewMockRunner(ctrl)
				m.EXPECT().PipeOutput("'/usr/bin/apptainer' 'pull' '-F' '/image.sif' 'docker://image:latest'")
				return m
			}(),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			for k, v := range tt.tarEnv {
				t.Setenv(k, v)
			}

			err := pullImages(tt.env, tt.gen, tt.msg, tt.run)
			tt.assertError(t, err)
		})
	}
}
