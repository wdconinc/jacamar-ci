package flux

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"gitlab.com/ecp-ci/jacamar-ci/internal/abstracts"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors/actions"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_batch"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_configure"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_logging"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_runmechanisms"
)

func Test_executor_runFlux(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tmpDir := t.TempDir()

	tests := map[string]struct {
		absExec     *abstracts.Executor
		mng         *mock_batch.MockManager
		tarAction   actions.Type
		assertError func(*testing.T, error)
	}{
		"allocate job successful": {
			absExec: &abstracts.Executor{
				Msg: func() *mock_logging.MockMessenger {
					m := mock_logging.NewMockMessenger(ctrl)
					m.EXPECT().Notify(gomock.Any(), gomock.Any()).Times(2)
					return m
				}(),
				Runner: func() *mock_runmechanisms.MockRunner {
					m := mock_runmechanisms.NewMockRunner(ctrl)
					m.EXPECT().PipeOutput(gomock.Any()).Return(nil)
					return m
				}(),
			},
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return(`{"jobs": [{"id":123,"state":"DEPEND","returncode":0}]}`, nil)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return(`{"jobs": [{"id":123,"state":"PRIORITY","returncode":0}]}`, nil)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return(`{"jobs": [{"id":123,"state":"RUN","returncode":0}]}`, nil)
				return m
			}(),
			tarAction: actions.AllocateAction,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"allocate job failed": {
			absExec: &abstracts.Executor{
				Msg: func() *mock_logging.MockMessenger {
					m := mock_logging.NewMockMessenger(ctrl)
					m.EXPECT().Notify(gomock.Any(), gomock.Any())
					m.EXPECT().Error("Failed to allocate compute resources")
					return m
				}(),
				Runner: func() *mock_runmechanisms.MockRunner {
					m := mock_runmechanisms.NewMockRunner(ctrl)
					m.EXPECT().PipeOutput(gomock.Any()).Return(errors.New("error message"))
					return m
				}(),
			},
			mng:       genericBatchMng(ctrl),
			tarAction: actions.AllocateAction,
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"allocate job unknown": {
			absExec: &abstracts.Executor{
				Msg: func() *mock_logging.MockMessenger {
					m := mock_logging.NewMockMessenger(ctrl)
					m.EXPECT().Notify(gomock.Any(), gomock.Any())
					return m
				}(),
				Runner: func() *mock_runmechanisms.MockRunner {
					m := mock_runmechanisms.NewMockRunner(ctrl)
					m.EXPECT().PipeOutput(gomock.Any()).Return(nil)
					return m
				}(),
			},
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return(`{"jobs": [{"id":123,"state":"UNKNOWN","returncode":0}]}`, nil)
				return m
			}(),
			tarAction: actions.AllocateAction,
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "submission unsuccessful")
			},
		},
		"detach job successful": {
			absExec: &abstracts.Executor{
				Msg: func() *mock_logging.MockMessenger {
					m := mock_logging.NewMockMessenger(ctrl)
					m.EXPECT().Notify(gomock.Any(), gomock.Any()).Times(2)
					return m
				}(),
				Runner: func() *mock_runmechanisms.MockRunner {
					m := mock_runmechanisms.NewMockRunner(ctrl)
					m.EXPECT().JobScriptOutput(tmpDir+"/detach", gomock.Any()).Return(nil)
					return m
				}(),
				ScriptPath: tmpDir + "/detach",
			},
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return(`{"jobs": [{"id":123,"state":"SCHED","returncode":0}]}`, nil)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return(`{"jobs": [{"id":123,"state":"RUN","returncode":0}]}`, nil)
				return m
			}(),
			tarAction: actions.DetachAction,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"detach job failed submission": {
			absExec: &abstracts.Executor{
				Msg: func() *mock_logging.MockMessenger {
					m := mock_logging.NewMockMessenger(ctrl)
					m.EXPECT().Notify(gomock.Any(), gomock.Any())
					return m
				}(),
				Runner: func() *mock_runmechanisms.MockRunner {
					m := mock_runmechanisms.NewMockRunner(ctrl)
					m.EXPECT().JobScriptOutput(tmpDir+"/detach", gomock.Any()).Return(errors.New("failed submission"))
					return m
				}(),
				ScriptPath: tmpDir + "/detach",
			},
			mng:       genericBatchMng(ctrl),
			tarAction: actions.DetachAction,
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"detach submission inactive": {
			absExec: &abstracts.Executor{
				Msg: func() *mock_logging.MockMessenger {
					m := mock_logging.NewMockMessenger(ctrl)
					m.EXPECT().Notify(gomock.Any(), gomock.Any())
					return m
				}(),
				Runner: func() *mock_runmechanisms.MockRunner {
					m := mock_runmechanisms.NewMockRunner(ctrl)
					m.EXPECT().JobScriptOutput(tmpDir+"/detach", gomock.Any()).Return(nil)
					return m
				}(),
				ScriptPath: tmpDir + "/detach",
			},
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return(`{"jobs": [{"id":123,"state":"INACTIVE","returncode":0}]}`, nil)
				return m
			}(),
			tarAction: actions.DetachAction,
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"detach submission cleanup": {
			absExec: &abstracts.Executor{
				Msg: func() *mock_logging.MockMessenger {
					m := mock_logging.NewMockMessenger(ctrl)
					m.EXPECT().Notify(gomock.Any(), gomock.Any())
					return m
				}(),
				Runner: func() *mock_runmechanisms.MockRunner {
					m := mock_runmechanisms.NewMockRunner(ctrl)
					m.EXPECT().JobScriptOutput(tmpDir+"/detach", gomock.Any()).Return(nil)
					return m
				}(),
				ScriptPath: tmpDir + "/detach",
			},
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return(`{"jobs": [{"id":123,"state":"CLEANUP","returncode":0}]}`, nil)
				return m
			}(),
			tarAction: actions.DetachAction,
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "completed unexpectedly")
			},
		},
		"detach submission failed wrapper": {
			absExec: &abstracts.Executor{
				Msg: func() *mock_logging.MockMessenger {
					m := mock_logging.NewMockMessenger(ctrl)
					m.EXPECT().Notify(gomock.Any(), gomock.Any())
					m.EXPECT().Error(gomock.Any(), gomock.Any())
					return m
				}(),
				Runner: func() *mock_runmechanisms.MockRunner {
					m := mock_runmechanisms.NewMockRunner(ctrl)
					m.EXPECT().JobScriptOutput(tmpDir+"/detach", gomock.Any()).Return(nil)
					return m
				}(),
				ScriptPath: tmpDir + "/detach",
			},
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return("", errors.New("failed request")).Times(3)
				return m
			}(),
			tarAction: actions.DetachAction,
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "unable to obtain job details")
			},
		},
		"cancel job successful": {
			absExec: &abstracts.Executor{
				Msg: func() *mock_logging.MockMessenger {
					m := mock_logging.NewMockMessenger(ctrl)
					m.EXPECT().Notify("Canceling Flux job %s...", gomock.Any())
					m.EXPECT().Notify(gomock.Eq("output"))
					return m
				}(),
				Runner: func() *mock_runmechanisms.MockRunner {
					m := mock_runmechanisms.NewMockRunner(ctrl)
					m.EXPECT().ReturnOutput(gomock.Any()).Return("output", nil)
					return m
				}(),
			},
			mng:       genericBatchMng(ctrl),
			tarAction: actions.CancelAction,
		},
		"cancel job error": {
			absExec: &abstracts.Executor{
				Msg: func() *mock_logging.MockMessenger {
					m := mock_logging.NewMockMessenger(ctrl)
					m.EXPECT().Notify("Canceling Flux job %s...", gomock.Any())
					m.EXPECT().Error(gomock.Eq("output"))
					return m
				}(),
				Runner: func() *mock_runmechanisms.MockRunner {
					m := mock_runmechanisms.NewMockRunner(ctrl)
					m.EXPECT().ReturnOutput(gomock.Any()).Return("output", errors.New("error message"))
					return m
				}(),
			},
			mng:       genericBatchMng(ctrl),
			tarAction: actions.CancelAction,
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"default submission failure": {
			absExec: &abstracts.Executor{
				Msg: logging.NewMessenger(),
				Runner: func() *mock_runmechanisms.MockRunner {
					m := mock_runmechanisms.NewMockRunner(ctrl)
					m.EXPECT().JobSuffixScriptOutput(gomock.Any(), "", gomock.Eq("flux alloc")).Return(errors.New("error message"))
					return m
				}(),
				Cfg:        genericCfg(ctrl),
				ScriptPath: t.TempDir(),
			},
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return("", nil)
				m.EXPECT().CommandUserWarning()
				return m
			}(),
			tarAction: actions.DefaultAction,
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"default functional": {
			absExec: &abstracts.Executor{
				Msg: logging.NewMessenger(),
				Runner: func() *mock_runmechanisms.MockRunner {
					m := mock_runmechanisms.NewMockRunner(ctrl)
					m.EXPECT().JobSuffixScriptOutput(gomock.Any(), "", gomock.Eq("flux alloc")).Return(nil)
					return m
				}(),
				Cfg:        genericCfg(ctrl),
				ScriptPath: t.TempDir(),
			},
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return(`{"jobs": [{"id":123,"result":"COMPLETED","returncode":0}]}`, nil)
				return m
			}(),
			tarAction: actions.DefaultAction,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"default failed": {
			absExec: &abstracts.Executor{
				Msg: logging.NewMessenger(),
				Runner: func() *mock_runmechanisms.MockRunner {
					m := mock_runmechanisms.NewMockRunner(ctrl)
					m.EXPECT().JobSuffixScriptOutput(gomock.Any(), "", gomock.Eq("flux alloc")).Return(nil)
					return m
				}(),
				Cfg:        genericCfg(ctrl),
				ScriptPath: t.TempDir(),
			},
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return(`{"jobs": [{"id":123,"result":"FAILED","returncode":42}]}`, nil)
				return m
			}(),
			tarAction: actions.DefaultAction,
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "exit code: 42")
			},
		},
		"default canceled": {
			absExec: &abstracts.Executor{
				Msg: logging.NewMessenger(),
				Runner: func() *mock_runmechanisms.MockRunner {
					m := mock_runmechanisms.NewMockRunner(ctrl)
					m.EXPECT().JobSuffixScriptOutput(gomock.Any(), "", gomock.Eq("flux alloc")).Return(nil)
					return m
				}(),
				Cfg:        genericCfg(ctrl),
				ScriptPath: t.TempDir(),
			},
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return(`{"jobs": [{"id":123,"result":"CANCELED","returncode":42}]}`, nil)
				return m
			}(),
			tarAction: actions.DefaultAction,
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "did not complete")
			},
		},
		"default timeout": {
			absExec: &abstracts.Executor{
				Msg: logging.NewMessenger(),
				Runner: func() *mock_runmechanisms.MockRunner {
					m := mock_runmechanisms.NewMockRunner(ctrl)
					m.EXPECT().JobSuffixScriptOutput(gomock.Any(), "", gomock.Eq("flux alloc")).Return(nil)
					return m
				}(),
				Cfg:        genericCfg(ctrl),
				ScriptPath: t.TempDir(),
			},
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return(`{"jobs": [{"id":123,"result":"TIMEOUT","returncode":42}]}`, nil)
				return m
			}(),
			tarAction: actions.DefaultAction,
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "job did not complete successfully")
			},
		},
		"default no result": {
			absExec: &abstracts.Executor{
				Msg: logging.NewMessenger(),
				Runner: func() *mock_runmechanisms.MockRunner {
					m := mock_runmechanisms.NewMockRunner(ctrl)
					m.EXPECT().JobSuffixScriptOutput(gomock.Any(), "", gomock.Eq("flux alloc")).Return(nil)
					return m
				}(),
				Cfg:        genericCfg(ctrl),
				ScriptPath: t.TempDir(),
			},
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return(`{"jobs": [{"id":123,"result":""}]}`, nil)
				return m
			}(),
			tarAction: actions.DefaultAction,
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "still in progress")
			},
		},
		"reattach job": {
			absExec: &abstracts.Executor{
				Cfg: func() *mock_configure.MockConfigurer {
					m := mock_configure.NewMockConfigurer(ctrl)
					m.EXPECT().Batch().Return(configure.Batch{
						SchedulerBin: "/usr/bin",
					}).AnyTimes()
					return m
				}(),
				Msg: func() *mock_logging.MockMessenger {
					m := mock_logging.NewMockMessenger(ctrl)
					m.EXPECT().Notify(gomock.Any(), gomock.Any())
					return m
				}(),
				Runner: func() *mock_runmechanisms.MockRunner {
					m := mock_runmechanisms.NewMockRunner(ctrl)
					m.EXPECT().JobSuffixScriptOutput(tmpDir+"/reattach", ")", gomock.Any()).Return(nil)
					return m
				}(),
				ScriptPath: tmpDir + "/reattach",
			},
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return(`{"jobs": [{"id":123,"state":"RUN","returncode":0,"uri":"ssh:/test"}]}`, nil)
				return m
			}(),
			tarAction: actions.ReattachAction,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"reattach failed to retrieve job details": {
			absExec: &abstracts.Executor{
				Cfg: func() *mock_configure.MockConfigurer {
					m := mock_configure.NewMockConfigurer(ctrl)
					m.EXPECT().Batch().Return(configure.Batch{
						SchedulerBin: "/usr/bin",
					}).AnyTimes()
					return m
				}(),
			},
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return("", errors.New("error message"))
				return m
			}(),
			tarAction: actions.ReattachAction,
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			e := &executor{
				absExec:   tt.absExec,
				mng:       tt.mng,
				jobName:   "ci-test_job",
				tarAction: tt.tarAction,
				sleepTime: 1 * time.Millisecond,
				stateFile: "state.out",
			}

			err := e.runFlux()

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}
