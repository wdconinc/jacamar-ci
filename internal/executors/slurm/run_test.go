package slurm

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"gitlab.com/ecp-ci/jacamar-ci/internal/abstracts"
	"gitlab.com/ecp-ci/jacamar-ci/internal/batch"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors/actions"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_batch"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_configure"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_runmechanisms"
)

func Test_executor_runSlurm(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	testMsg := logging.NewMessenger()

	defCfg := mock_configure.NewMockConfigurer(ctrl)
	defCfg.EXPECT().Batch().Return(configure.Batch{}).AnyTimes()

	type fields struct {
		absExec   *abstracts.Executor
		mng       batch.Manager
		tarAction actions.Type
		outFile   string
	}
	tests := map[string]struct {
		fields      fields
		assertError func(*testing.T, error)
	}{
		"default actions": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg: defCfg,
					Msg: testMsg,
					Runner: func() *mock_runmechanisms.MockRunner {
						m := mock_runmechanisms.NewMockRunner(ctrl)
						m.EXPECT().JobScriptOutput("/tmp/example.script", gomock.Any())
						m.EXPECT().SigtermReceived().Return(false).AnyTimes()
						return m
					}(),
					ScriptPath: "/tmp/example.script",
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return("COMPLETED", nil)
					return m
				}(),
				outFile: t.TempDir() + "/test.out",
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"detach actions": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg: defCfg,
					Msg: testMsg,
					Runner: func() *mock_runmechanisms.MockRunner {
						m := mock_runmechanisms.NewMockRunner(ctrl)
						m.EXPECT().JobScriptOutput("/tmp/example.script", gomock.Any())
						m.EXPECT().SigtermReceived().Return(false).AnyTimes()
						return m
					}(),
					ScriptPath: "/tmp/example.script",
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return("RUNNING", nil)
					return m
				}(),
				outFile:   t.TempDir() + "/test.out",
				tarAction: actions.DetachAction,
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"detach error": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg: defCfg,
					Msg: testMsg,
					Runner: func() *mock_runmechanisms.MockRunner {
						m := mock_runmechanisms.NewMockRunner(ctrl)
						m.EXPECT().JobScriptOutput("/tmp/example.script", gomock.Any()).Return(errors.New("error message"))
						m.EXPECT().SigtermReceived().Return(false).AnyTimes()
						return m
					}(),
					ScriptPath: "/tmp/example.script",
				},
				mng:       genericBatchMng(ctrl),
				outFile:   t.TempDir() + "/test.out",
				tarAction: actions.DetachAction,
			},
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"reattach job": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg: defCfg,
					Msg: testMsg,
					Runner: func() *mock_runmechanisms.MockRunner {
						m := mock_runmechanisms.NewMockRunner(ctrl)
						m.EXPECT().JobScriptOutput("/tmp/example.script", gomock.Any())
						m.EXPECT().SigtermReceived().Return(false).AnyTimes()
						return m
					}(),
					ScriptPath: "/tmp/example.script",
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), "jobid.out", gomock.Any()).Return("Submitted batch job 1234", nil)
					return m
				}(),
				outFile:   t.TempDir() + "/test.out",
				tarAction: actions.ReattachAction,
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"unable to retrieve JobID": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg:        defCfg,
					Msg:        testMsg,
					ScriptPath: "/tmp/example.script",
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), "jobid.out", gomock.Any()).Return("error output", errors.New("error message"))
					return m
				}(),
				outFile:   t.TempDir() + "/test.out",
				tarAction: actions.ReattachAction,
			},
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "failed to identify job in queue")
			},
		},
		"cancel job": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg: defCfg,
					Msg: testMsg,
					Runner: func() *mock_runmechanisms.MockRunner {
						m := mock_runmechanisms.NewMockRunner(ctrl)
						m.EXPECT().FileOutput("exit.out", gomock.Any()).Return("error output", errors.New("error message"))
						m.EXPECT().SigtermReceived().Return(false).AnyTimes()
						return m
					}(),
					ScriptPath: "/tmp/example.script",
				},
				mng:       genericBatchMng(ctrl),
				outFile:   t.TempDir() + "/test.out",
				tarAction: actions.CancelAction,
			},
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},

		"cancel job successfully": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg: defCfg,
					Msg: testMsg,
					Runner: func() *mock_runmechanisms.MockRunner {
						m := mock_runmechanisms.NewMockRunner(ctrl)
						m.EXPECT().FileOutput("exit.out", gomock.Any()).Return("canceled", nil)
						m.EXPECT().SigtermReceived().Return(false).AnyTimes()
						return m
					}(),
					ScriptPath: "/tmp/example.script",
				},
				mng:       genericBatchMng(ctrl),
				outFile:   t.TempDir() + "/test.out",
				tarAction: actions.CancelAction,
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"slurm pending": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg: func() *mock_configure.MockConfigurer {
						m := mock_configure.NewMockConfigurer(ctrl)
						m.EXPECT().Batch().Return(configure.Batch{}).AnyTimes()
						return m
					}(),
					Msg: testMsg,
					Runner: func() *mock_runmechanisms.MockRunner {
						m := mock_runmechanisms.NewMockRunner(ctrl)
						m.EXPECT().JobScriptOutput(gomock.Eq("/tmp/example.script"), gomock.Any())
						m.EXPECT().SigtermReceived().Return(false).AnyTimes()
						return m
					}(),
					ScriptPath: "/tmp/example.script",
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return("PENDING", nil)
					return m
				}(),
				outFile: t.TempDir() + "/test.out",
			},
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "job still in progress")
			},
		},
		"allocate": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg: defCfg,
					Msg: testMsg,
					Runner: func() *mock_runmechanisms.MockRunner {
						m := mock_runmechanisms.NewMockRunner(ctrl)
						m.EXPECT().PipeOutput(gomock.Any()).Return(nil)
						m.EXPECT().SigtermReceived().Return(false).AnyTimes()
						return m
					}(),
					ScriptPath: "/tmp/example.script",
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return("RUNNING", nil)
					return m
				}(),
				outFile:   t.TempDir() + "/test.out",
				tarAction: actions.AllocateAction,
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"allocation error": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg: defCfg,
					Msg: testMsg,
					Runner: func() *mock_runmechanisms.MockRunner {
						m := mock_runmechanisms.NewMockRunner(ctrl)
						m.EXPECT().PipeOutput(gomock.Any()).Return(errors.New("error message"))
						return m
					}(),
					ScriptPath: "/tmp/example.script",
				},
				mng:       genericBatchMng(ctrl),
				outFile:   t.TempDir() + "/test.out",
				tarAction: actions.AllocateAction,
			},
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			e := &executor{
				absExec:      tt.fields.absExec,
				mng:          tt.fields.mng,
				jobName:      "ci-test",
				outFile:      tt.fields.outFile,
				tarAction:    tt.fields.tarAction,
				sleepTime:    1 * time.Second,
				stateFile:    "state.out",
				jobIDFile:    "jobid.out",
				exitCodeFile: "exit.out",
			}

			err := e.runSlurm()

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func Test_constructDebugCommands(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	e := &executor{
		absExec: &abstracts.Executor{
			Msg: logging.NewMessenger(),
		},
		jobName:   "test-name",
		outFile:   "/out.file",
		jobIDFile: "/jobid.file",
		mng: func() *mock_batch.MockManager {
			m := mock_batch.NewMockManager(ctrl)
			m.EXPECT().BatchCmd(gomock.Any()).DoAndReturn(func(s string) string {
				return "slurm " + s
			}).AnyTimes()
			m.EXPECT().UserArgs().Return("--user").AnyTimes()
			m.EXPECT().StateCmd().Return("salloc")
			m.EXPECT().FileOutWrapper(gomock.Any(), "/jobid.file", gomock.Any()).Return("123", nil)
			return m
		}(),
		debug: true,
	}

	t.Run("constructSbatchCommand", func(t *testing.T) {
		got := e.constructSbatchCommand()
		assert.Equal(t, "slurm --wait  --job-name=test-name --output=/out.file --user --verbose", got)
	})

	t.Run("constructSallocCommand", func(t *testing.T) {
		got := e.constructSallocCommand()
		assert.Equal(t, "slurm --no-shell --job-name=test-name --user --verbose", got)
	})

	t.Run("constructSrunCommand", func(t *testing.T) {
		got, err := e.constructSrunCommand()
		assert.NoError(t, err)
		assert.Equal(t, "slurm --wait=0 --jobid=123 --output=/out.file --job-name=test-name --user --verbose", got)
	})
}
