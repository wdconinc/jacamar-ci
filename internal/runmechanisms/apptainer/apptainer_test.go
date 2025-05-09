package apptainer

import (
	"errors"
	"io"
	"os"
	"reflect"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/configure"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/logging"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_command"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_logging"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_runmechanisms"
)

type appTests struct {
	stage  string
	tarEnv map[string]string

	cmdr command.Commander
	env  envparser.ExecutorEnv
	gen  configure.General
	msg  logging.Messenger
	run  runmechanisms.Runner

	assertError  func(*testing.T, error)
	assertRunner func(*testing.T, runmechanisms.Runner)
	assertString func(*testing.T, string)
}

// testSysLog is an empty logger, syslog tested via Pavilion2 primarily.
var testSysLog *logrus.Entry

func init() {
	ll := logrus.New()
	ll.Out = io.Discard
	testSysLog = logrus.NewEntry(ll)
}

func Test_PrepSetup(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tests := map[string]appTests{
		"valid request with allowlist": {
			gen: configure.General{
				Executor: "shell",
				Apptainer: configure.Apptainer{
					ImageAllowlist: []string{
						`^registry.example.com\default/image:.*$`,
						`^registry.example.com\/group/.*$`,
					},
				},
			},
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					ImageName: "registry.example.com/group/test:latest",
				},
			},
			run: func() runmechanisms.Runner {
				m := mock_runmechanisms.NewMockRunner(ctrl)
				m.EXPECT().PipeOutput(gomock.Any()).Times(1)
				return m
			}(),
			msg: func() logging.Messenger {
				m := mock_logging.NewMockMessenger(ctrl)
				m.EXPECT().Stdout(gomock.Any()).AnyTimes()
				return m
			}(),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"invalid request with allowlist": {
			gen: configure.General{
				Executor: "shell",
				Apptainer: configure.Apptainer{
					ImageAllowlist: []string{
						`^registry.example.com\default/image:.*$`,
						`^registry.example.com\/group/.*$`,
					},
				},
			},
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					ImageName: "registry.example.io/group/test:latest",
				},
			},
			msg: func() logging.Messenger {
				m := mock_logging.NewMockMessenger(ctrl)
				m.EXPECT().Error(gomock.Any()).Times(1)
				return m
			}(),
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "image not allowed")
			},
		},
		"force mechanism": {
			gen: configure.General{
				ForceMechanism: true,
			},
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "force_mechanism not supported")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := PrepSetup(tt.env, tt.gen, tt.msg, tt.run)
			tt.assertError(t, err)
		})
	}
}

func Test_NewMechanism(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tests := map[string]appTests{
		"prepare_exec user messages": {
			stage: glstages.PrepareExecStr,
			gen: configure.General{
				Executor: "shell",
				Apptainer: configure.Apptainer{
					UserVolumeVariable: "TEST_VOLUMES",
				},
			},
			msg: func() logging.Messenger {
				m := mock_logging.NewMockMessenger(ctrl)
				m.EXPECT().Notify(gomock.Any()).AnyTimes()
				m.EXPECT().Stdout(gomock.Any(), gomock.Any()).AnyTimes()
				return m
			}(),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertRunner: func(t *testing.T, r runmechanisms.Runner) {
				assert.Equal(t, "basic.Mechanism", reflect.TypeOf(r).String())
			},
		},
		"cleanup_exec basic mechanism": {
			stage: glstages.CleanupExecStr,
			gen: configure.General{
				Executor: "shell",
			},
			msg: func() logging.Messenger {
				m := mock_logging.NewMockMessenger(ctrl)
				return m
			}(),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertRunner: func(t *testing.T, r runmechanisms.Runner) {
				assert.Equal(t, "basic.Mechanism", reflect.TypeOf(r).String())
			},
		},
		"step_script (build_script) only": {
			stage: glstages.BuildScriptStr,
			gen: configure.General{
				Executor:  "shell",
				Apptainer: configure.Apptainer{},
			},
			msg: func() logging.Messenger {
				m := mock_logging.NewMockMessenger(ctrl)
				m.EXPECT().Stdout(gomock.Eq("Apptainer run command: %s"), gomock.Any()).AnyTimes()
				return m
			}(),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertRunner: func(t *testing.T, r runmechanisms.Runner) {
				assert.Equal(t, "apptainer.mechanism", reflect.TypeOf(r).String())
			},
		},
		"run script errors": {
			stage: glstages.AfterScriptStr,
			gen: configure.General{
				Executor: "shell",
			},
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					ScriptDir: t.TempDir(),
				},
			},
			msg: func() logging.Messenger {
				m := mock_logging.NewMockMessenger(ctrl)
				return m
			}(),
			cmdr: func() command.Commander {
				m := mock_command.NewMockCommander(ctrl)
				m.EXPECT().SigtermReceived().Return(false).Times(2)
				m.EXPECT().ReturnOutput(gomock.Any()).Return("", errors.New("return error"))
				m.EXPECT().PipeOutput(gomock.Any()).Return(errors.New("pipe error"))
				return m
			}(),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertRunner: func(t *testing.T, r runmechanisms.Runner) {
				_, err := r.JobScriptReturn("", nil)
				assert.ErrorContains(t, err, "return error", "JobScriptReturn")
				assert.ErrorContains(t, r.JobScriptOutput("", nil), "pipe error", "JobScriptReturn")
			},
		},
		"PrepScript error": {
			stage: glstages.PrepareExecStr,
			gen: configure.General{
				Executor: "shell",
				Apptainer: configure.Apptainer{
					ApplicationPath: "/usr/bin",
					PrepScript:      t.TempDir() + "/missing.bash",
				},
			},
			cmdr: func() command.Commander {
				m := mock_command.NewMockCommander(ctrl)
				m.EXPECT().ReturnOutput(gomock.Any()).Return("script error", errors.New("error message"))
				return m
			}(),
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "failed to run PrepScript")
			},
		},
		"get_sources no image": {
			stage: glstages.GetSourcesStr,
			gen: configure.General{
				Executor:     "shell",
				RunMechanism: "apptainer",
				Apptainer:    configure.Apptainer{},
			},
			msg: func() logging.Messenger {
				m := mock_logging.NewMockMessenger(ctrl)
				return m
			}(),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertRunner: func(t *testing.T, r runmechanisms.Runner) {
				assert.Equal(t, "basic.Mechanism", reflect.TypeOf(r).String())
			},
		},
		"sigterm received": {
			stage: glstages.AfterScriptStr,
			gen: configure.General{
				Executor: "shell",
			},
			msg: func() logging.Messenger {
				m := mock_logging.NewMockMessenger(ctrl)
				return m
			}(),
			cmdr: func() command.Commander {
				m := mock_command.NewMockCommander(ctrl)
				m.EXPECT().SigtermReceived().Return(true).Times(2)
				return m
			}(),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertRunner: func(t *testing.T, r runmechanisms.Runner) {
				_, err := r.JobScriptReturn("test", nil)
				assert.NoError(t, err, "JobScriptReturn")
				assert.NoError(t, r.JobScriptOutput("test", nil), "JobScriptReturn")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if tt.env.StatefulEnv.ScriptDir != "" {
				_ = os.MkdirAll(tt.env.StatefulEnv.ScriptDir, 0700)
			}

			got, err := NewMechanism(
				tt.cmdr,
				tt.env,
				tt.gen,
				tt.msg,
				tt.stage,
			)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertRunner != nil {
				tt.assertRunner(t, got)
			}
			if tt.assertString != nil {
				tt.assertString(t, tt.env.StatefulEnv.ScriptDir)
			}
		})
	}
}
