package apptainer

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/configure"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_logging"
)

func Test_buildAppRun(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	defEnv := envparser.ExecutorEnv{
		RequiredEnv: envparser.RequiredEnv{},
		StatefulEnv: envparser.StatefulEnv{
			BuildsDir: "/ci/build",
			CacheDir:  "/ci/cache",
			ScriptDir: "/ci/script",
		},
	}

	tests := map[string]appTests{
		"step_script + user arguments/vols": {
			stage: glstages.StepScriptStr,
			gen: configure.General{
				Apptainer: configure.Apptainer{
					UserVolumeVariable: "VOL",
				},
			},
			tarEnv: map[string]string{
				envkeys.UserEnvPrefix + "VOL_1":                      "/vol/one",
				envkeys.UserEnvPrefix + "VOL_2":                      "/vol/two",
				envkeys.UserEnvPrefix + envkeys.JacamarApptainerArgs: "--rocm",
			},
			env: defEnv,
			msg: func() *mock_logging.MockMessenger {
				m := mock_logging.NewMockMessenger(ctrl)
				m.EXPECT().Stdout("Apptainer run command: %s", gomock.Any())
				return m
			}(),
			assertString: func(t *testing.T, s string) {
				assert.Contains(t, s, "'--rocm'")
				assert.Contains(t, s, "/vol/one")
				assert.Contains(t, s, "/vol/two")
			},
		},
		"user arguments disabled": {
			stage: glstages.AfterScriptStr,
			gen: configure.General{
				Apptainer: configure.Apptainer{
					DisableUserArgs: true,
				},
			},
			tarEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.JacamarApptainerArgs: "--rocm",
			},
			env: defEnv,
			assertString: func(t *testing.T, s string) {
				assert.NotContains(t, s, "'--rocm'")
			},
		},
		"bad user arguments": {
			stage: glstages.AfterScriptStr,
			gen: configure.General{
				Apptainer: configure.Apptainer{
					UserVolumeVariable: "VOL",
				},
			},
			tarEnv: map[string]string{
				envkeys.UserEnvPrefix + "VOL_1":                      "/vol/one\n",
				envkeys.UserEnvPrefix + envkeys.JacamarApptainerArgs: "--rocm\"\n",
			},
			msg: func() *mock_logging.MockMessenger {
				m := mock_logging.NewMockMessenger(ctrl)
				m.EXPECT().Warn("invalid directory detected in VOL_1")
				m.EXPECT().Warn("Error encountered parsing %s value: %s", gomock.Any(), gomock.Any())
				return m
			}(),
			env: defEnv,
			assertString: func(t *testing.T, s string) {
				assert.NotContains(t, s, "--rocm")
				assert.NotContains(t, s, "/vol/one")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			for k, v := range tt.tarEnv {
				t.Setenv(k, v)
			}

			got := buildAppRun(tt.gen, tt.env, tt.msg, tt.stage)
			tt.assertString(t, got)
		})
	}
}
