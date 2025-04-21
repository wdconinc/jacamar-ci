package runnerinit

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/configure"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/logging"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_logging"
)

type runTests struct {
	stage string

	cmdr command.Commander
	env  envparser.ExecutorEnv
	gen  configure.General
	msg  logging.Messenger
	run  runmechanisms.Runner

	targetEnv map[string]string

	assertError  func(*testing.T, error)
	assertRunner func(*testing.T, runmechanisms.Runner)
	assertString func(*testing.T, string)
}

func TestInitializeUserRunner(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	msg := mock_logging.NewMockMessenger(ctrl)
	msg.EXPECT().Stdout(gomock.Eq("Podman run command: %s"), gomock.Any()).AnyTimes()

	tests := map[string]runTests{
		"unknown mechanism": {
			gen: configure.General{
				RunMechanism:   "bash",
				ForceMechanism: true,
			},
			stage: glstages.StepScriptStr,
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"unknown user variable": {
			gen: configure.General{
				RunMechanism: "podman",
			},
			stage: glstages.StepScriptStr,
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.JacamarNoMechanism: "unknown",
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertRunner: func(t *testing.T, r runmechanisms.Runner) {
				assert.Equal(t, "basic.Mechanism", reflect.TypeOf(r).String())
			},
		},
		"user override": {
			gen: configure.General{
				RunMechanism: "podman",
			},
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.JacamarNoMechanism: "1",
			},
			stage: glstages.StepScriptStr,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertRunner: func(t *testing.T, r runmechanisms.Runner) {
				assert.Equal(t, "basic.Mechanism", reflect.TypeOf(r).String())
			},
		},
		"force run_mechanism": {
			gen: configure.General{
				RunMechanism:   "podman",
				ForceMechanism: true,
			},
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.JacamarNoMechanism: "1",
			},
			stage: glstages.StepScriptStr,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertRunner: func(t *testing.T, r runmechanisms.Runner) {
				assert.Equal(t, "podman.mechanism", reflect.TypeOf(r).String())
			},
		},
		"defaults no configs": {
			stage: glstages.StepScriptStr,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertRunner: func(t *testing.T, r runmechanisms.Runner) {
				assert.Equal(t, "basic.Mechanism", reflect.TypeOf(r).String())
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			for k, v := range tt.targetEnv {
				t.Setenv(k, v)
			}

			if tt.msg == nil {
				tt.msg = msg
			}

			got, err := InitializeUserRunner(tt.cmdr, tt.env, tt.gen, tt.msg, tt.stage)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertRunner != nil {
				tt.assertRunner(t, got)
			}
		})
	}
}

func TestPrepareRunner(t *testing.T) {
	tests := map[string]runTests{
		"missing runner_image": {
			gen: configure.General{
				RunMechanism:   "podman",
				ForceMechanism: true,
			},
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					ImageName: "registry.example.io/group/test:latest",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "runner_image")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			for k, v := range tt.targetEnv {
				t.Setenv(k, v)
			}

			err := PrepareRunner(tt.env, tt.gen, tt.msg, tt.run, glstages.PrepareExecStr)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func Test_idUserMech(t *testing.T) {
	tests := map[string]runTests{
		"default": {
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, defaultMech, s)
			},
		},
		"podman stateful image name": {
			gen: configure.General{
				RunMechanism: podmanMech,
			},
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					ImageName: "example:latest",
				},
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, podmanMech, s)
			},
		},
		"podman response image name": {
			gen: configure.General{
				RunMechanism: podmanMech,
			},
			env: envparser.ExecutorEnv{
				JobResponse: envparser.JobResponse{
					Image: envparser.Image{
						Name: "example:latest",
					},
				},
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, podmanMech, s)
			},
		},
		"charliecloud response image name": {
			gen: configure.General{
				RunMechanism: chMech,
			},
			env: envparser.ExecutorEnv{
				JobResponse: envparser.JobResponse{
					Image: envparser.Image{
						Name: "example:latest",
					},
				},
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, chMech, s)
			},
		},
		"multiple mechanisms user value": {
			gen: configure.General{
				RunMechanisms: []string{podmanMech, chMech},
			},
			env: envparser.ExecutorEnv{
				JobResponse: envparser.JobResponse{
					Image: envparser.Image{
						Name: "example:latest",
					},
				},
			},
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.JacamarRunMechanism: "Charliecloud",
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, chMech, s)
			},
		},
		"multiple mechanisms no override": {
			gen: configure.General{
				RunMechanisms: []string{podmanMech, chMech},
			},
			env: envparser.ExecutorEnv{
				JobResponse: envparser.JobResponse{
					Image: envparser.Image{
						Name: "example:latest",
					},
				},
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, podmanMech, s)
			},
		},
		"invalid user value": {
			gen: configure.General{
				RunMechanisms: []string{podmanMech, chMech},
			},
			env: envparser.ExecutorEnv{
				JobResponse: envparser.JobResponse{
					Image: envparser.Image{
						Name: "example:latest",
					},
				},
			},
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.JacamarRunMechanism: "sh3ll",
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, podmanMech, s)
			},
			stage: glstages.PrepareExecStr,
		},
		"unsupported user value": {
			gen: configure.General{
				RunMechanisms: []string{podmanMech, chMech},
			},
			env: envparser.ExecutorEnv{
				JobResponse: envparser.JobResponse{
					Image: envparser.Image{
						Name: "example:latest",
					},
				},
			},
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.JacamarRunMechanism: "docker",
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, podmanMech, s)
			},
			stage: glstages.PrepareExecStr,
		},
		"apptainer response image name": {
			gen: configure.General{
				RunMechanism: apptainerMech,
			},
			env: envparser.ExecutorEnv{
				JobResponse: envparser.JobResponse{
					Image: envparser.Image{
						Name: "example:latest",
					},
				},
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, apptainerMech, s)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			for k, v := range tt.targetEnv {
				t.Setenv(k, v)
			}

			got := idUserMech(tt.env, tt.gen, tt.stage, logging.NewMessenger())

			if tt.assertString != nil {
				tt.assertString(t, got)
			}
		})
	}
}
