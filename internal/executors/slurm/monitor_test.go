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
	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_batch"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_configure"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_logging"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_runmechanisms"
)

func Test_executor_monitorJob(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	cfg := mock_configure.NewMockConfigurer(ctrl)
	cfg.EXPECT().Batch().Return(configure.Batch{
		NFSTimeout: "5s",
	})

	run := mock_runmechanisms.NewMockRunner(ctrl)
	run.EXPECT().RequestContext().Return(nil).AnyTimes()

	msg := mock_logging.NewMockMessenger(ctrl)
	msg.EXPECT().Warn("Unable to monitor output file (%s): %s", gomock.Any(), gomock.Any())
	msg.EXPECT().Stdout("Jacamar will attempt to cancel job (%s)", gomock.Any())

	taiError := mock_batch.NewMockManager(ctrl)
	taiError.EXPECT().TailFiles(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("tail error"))
	taiError.EXPECT().MonitorTermination(gomock.Any(), nil, "--name= --quiet", gomock.Any()).Return()
	taiError.EXPECT().NFSTimeout(gomock.Eq("5s"), gomock.Any())
	taiError.EXPECT().StopCmd().Return("scancel")
	taiError.EXPECT().NFSTimeout(gomock.Any(), gomock.Any()).Return().AnyTimes()
	taiError.EXPECT().UserArgs().Return("-N1 args")

	t.Run("job completed, channel closed", func(t *testing.T) {
		e := &executor{
			absExec: &abstracts.Executor{
				Cfg:    cfg,
				Msg:    msg,
				Runner: run,
				Env: envparser.ExecutorEnv{
					StatefulEnv: envparser.StatefulEnv{
						ScriptDir: t.TempDir(),
					},
				},
			},
			mng: taiError,
		}

		e.monitorJob(nil)
	})
}

func Test_executor_constructStopArg(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	type fields struct {
		absExec *abstracts.Executor
		jobName string
		mng     batch.Manager
	}
	tests := map[string]struct {
		targetEnv    map[string]string
		debug        bool
		fields       fields
		assertString func(*testing.T, string)
	}{
		"default when invalid variable": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.SchedulerSignal: "!TEST",
			},
			fields: fields{
				jobName: "test",
				absExec: &abstracts.Executor{
					Msg: func() *mock_logging.MockMessenger {
						m := mock_logging.NewMockMessenger(ctrl)
						m.EXPECT().Warn("Reverting standard scancel command: ", gomock.Any())
						return m
					}(),
				},
				mng: genericBatchMng(ctrl),
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, "--name=test --quiet", s)
			},
		},
		"user-defined signal": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.SchedulerSignal: "USR1",
			},
			fields: fields{
				jobName: "test",
				absExec: &abstracts.Executor{
					Msg: func() *mock_logging.MockMessenger {
						m := mock_logging.NewMockMessenger(ctrl)
						m.EXPECT().Stdout("Using signal USR1 if scancel is required")
						return m
					}(),
				},
				mng: genericBatchMng(ctrl),
			},
			assertString: func(t *testing.T, s string) {
				assert.Contains(t, s, "--signal=USR1")
			},
		},
		"debug logging": {
			fields: fields{
				jobName: "test",
				absExec: &abstracts.Executor{},
				mng:     genericBatchMng(ctrl),
			},
			debug: true,
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, "--name=test --verbose", s)
			},
		},
		"user-defined args": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.SchedulerStopArgs: "-M all",
			},
			fields: fields{
				jobName: "test",
				absExec: &abstracts.Executor{},
				mng: func() *mock_batch.MockManager {
					m := mock_batch.NewMockManager(ctrl)
					m.EXPECT().UserArgs().Return("-M test").AnyTimes()
					return m
				}(),
			},
			assertString: func(t *testing.T, s string) {
				assert.NotContains(t, s, "-M test")
			},
		},
		"inject cluster": {
			fields: fields{
				jobName: "test",
				absExec: &abstracts.Executor{},
				mng: func() *mock_batch.MockManager {
					m := mock_batch.NewMockManager(ctrl)
					m.EXPECT().UserArgs().Return("-M test").AnyTimes()
					return m
				}(),
			},
			assertString: func(t *testing.T, s string) {
				assert.Contains(t, s, "-M test")
			},
		},
		"FF disable inject cluster": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.FFDisableAddArgs: "true",
			},
			fields: fields{
				jobName: "test",
				absExec: &abstracts.Executor{},
				mng: func() *mock_batch.MockManager {
					m := mock_batch.NewMockManager(ctrl)
					m.EXPECT().UserArgs().Return("-M test").AnyTimes()
					return m
				}(),
			},
			assertString: func(t *testing.T, s string) {
				assert.NotContains(t, s, "-M test")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			for k, v := range tt.targetEnv {
				t.Setenv(k, v)
			}

			e := &executor{
				absExec: tt.fields.absExec,
				jobName: tt.fields.jobName,
				debug:   tt.debug,
				mng:     tt.fields.mng,
			}
			got := e.constructStopArg()

			tt.assertString(t, got)
		})
	}
}

func Test_executor_verifyJobState(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	cfg := mock_configure.NewMockConfigurer(ctrl)
	cfg.EXPECT().Batch().Return(configure.Batch{}).AnyTimes()

	fluxCfg := mock_configure.NewMockConfigurer(ctrl)
	fluxCfg.EXPECT().Batch().Return(configure.Batch{
		FluxSacctReplacement: true,
	}).AnyTimes()

	type fields struct {
		absExec   *abstracts.Executor
		mng       batch.Manager
		jobName   string
		sacctJSON bool
	}
	tests := map[string]struct {
		fields      fields
		assertError func(*testing.T, error)
	}{
		"unable to retrieve state": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg: cfg,
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("state.out"), gomock.Any()).Return("error output", errors.New("error message"))
					return m
				}(),
			},
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "error output")
			},
		},
		"job pending": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg: cfg,
					Msg: func() *mock_logging.MockMessenger {
						m := mock_logging.NewMockMessenger(ctrl)
						m.EXPECT().Notify(gomock.Any(), gomock.Eq("job-name"), gomock.Any())
						return m
					}(),
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("state.out"), gomock.Any()).Return("PENDING", nil)
					return m
				}(),
				jobName: "job-name",
			},
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "job still in progress")
			},
		},
		"job completed": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg: cfg,
					Msg: func() *mock_logging.MockMessenger {
						m := mock_logging.NewMockMessenger(ctrl)
						m.EXPECT().Notify(gomock.Any(), gomock.Eq("job-name"), gomock.Any())
						return m
					}(),
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("state.out"), gomock.Any()).Return("COMPLETED", nil)
					return m
				}(),
				jobName: "job-name",
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"job failed": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg: cfg,
					Msg: func() *mock_logging.MockMessenger {
						m := mock_logging.NewMockMessenger(ctrl)
						m.EXPECT().Notify(gomock.Any(), gomock.Eq("job-name"), gomock.Any())
						return m
					}(),
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("state.out"), gomock.Any()).Return("FAILED", nil)
					m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("exit.out"), gomock.Any()).Return("  42:0  ", nil)
					return m
				}(),
				jobName: "job-name",
			},
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "job failed with exit code: 42")
			},
		},
		"empty sacct return": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg: cfg,
					Msg: func() *mock_logging.MockMessenger {
						m := mock_logging.NewMockMessenger(ctrl)
						m.EXPECT().Notify(gomock.Any(), gomock.Eq("job-name"), gomock.Any())
						return m
					}(),
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("state.out"), gomock.Any()).Return("FAILED", nil)
					m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("exit.out"), gomock.Any()).Return("", nil)
					return m
				}(),
				jobName: "job-name",
			},
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "unable to parse exit code")
			},
		},
		"sacct error": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg: cfg,
					Msg: func() *mock_logging.MockMessenger {
						m := mock_logging.NewMockMessenger(ctrl)
						m.EXPECT().Notify(gomock.Any(), gomock.Eq("job-name"), gomock.Any())
						return m
					}(),
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("state.out"), gomock.Any()).Return("FAILED", nil)
					m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("exit.out"), gomock.Any()).Return("", errors.New("sacct error"))
					return m
				}(),
				jobName: "job-name",
			},
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "unable to obtain output")
			},
		},
		"job resizing": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg: cfg,
					Msg: func() *mock_logging.MockMessenger {
						m := mock_logging.NewMockMessenger(ctrl)
						m.EXPECT().Notify(gomock.Any(), gomock.Eq("job-name"), gomock.Any())
						return m
					}(),
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("state.out"), gomock.Any()).Return("RS", nil)
					return m
				}(),
				jobName: "job-name",
			},
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "job still in progress")
			},
		},
		"job failed sacct --json": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg: cfg,
					Msg: logging.NewMessenger(),
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("state.out"), gomock.Any()).Return(`{"jobs": [{"derived_exit_code": {"return_code": {"set": true,"number": 42}},"state": {"current": ["FAILED"]}}]}`, nil)
					m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("exit.out"), gomock.Any()).Return(`{"jobs": [{"derived_exit_code": {"return_code": {"set": true,"number": 42}},"state": {"current": ["FAILED"]}}]}`, nil)
					return m
				}(),
				jobName:   "job-name",
				sacctJSON: true,
			},
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "job failed with exit code: 42")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			e := &executor{
				absExec:      tt.fields.absExec,
				mng:          tt.fields.mng,
				jobName:      tt.fields.jobName,
				stateFile:    "state.out",
				exitCodeFile: "exit.out",
				sacct:        true,
				sacctJSON:    tt.fields.sacctJSON,
			}
			err := e.verifyJobState()

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func Test_executor_verifyJobState_flux(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	cfg := mock_configure.NewMockConfigurer(ctrl)
	cfg.EXPECT().Batch().Return(configure.Batch{
		FluxSacctReplacement: true,
	}).AnyTimes()

	type fields struct {
		absExec *abstracts.Executor
		mng     batch.Manager
		jobName string
	}
	tests := map[string]struct {
		fields      fields
		assertError func(*testing.T, error)
	}{
		"unable to retrieve state": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg: cfg,
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return("error output", errors.New("error message"))
					return m
				}(),
			},
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "error output")
			},
		},
		"job completed": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg: cfg,
					Msg: func() *mock_logging.MockMessenger {
						m := mock_logging.NewMockMessenger(ctrl)
						m.EXPECT().Stdout(gomock.Any(), "COMPLETED")
						m.EXPECT().Notify(gomock.Any(), gomock.Eq("job-name"), gomock.Any())
						return m
					}(),
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return(`{"jobs": [{"id":123,"returncode":0,"result":"COMPLETED"}]}`, nil)
					return m
				}(),
				jobName: "job-name",
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"job failed": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg: cfg,
					Msg: func() *mock_logging.MockMessenger {
						m := mock_logging.NewMockMessenger(ctrl)
						m.EXPECT().Stdout(gomock.Any(), "FAILED")
						m.EXPECT().Notify(gomock.Any(), gomock.Eq("job-name"), gomock.Any())
						return m
					}(),
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return(`{"jobs": [{"id":123,"returncode":3,"result":"FAILED"}]}`, nil)
					return m
				}(),
				jobName: "job-name",
			},
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "job failed with exit code: 3")
			},
		},
		"unknown status": {
			fields: fields{
				absExec: &abstracts.Executor{
					Cfg: cfg,
					Msg: func() *mock_logging.MockMessenger {
						m := mock_logging.NewMockMessenger(ctrl)
						m.EXPECT().Stdout(gomock.Any(), "NONE")
						m.EXPECT().Notify(gomock.Any(), gomock.Eq("job-name"), gomock.Any())
						return m
					}(),
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return(`{"jobs": [{"id":123,"returncode":0,"result":"unknown"}]}`, nil)
					return m
				}(),
				jobName: "job-name",
			},
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "job did not complete successfully")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			e := &executor{
				absExec:      tt.fields.absExec,
				mng:          tt.fields.mng,
				jobName:      tt.fields.jobName,
				stateFile:    "state.out",
				exitCodeFile: "exit.out",
				sacct:        true,
			}

			err := e.verifyJobState()
			tt.assertError(t, err)
		})
	}
}

func Test_executor_waitForRunning(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	type fields struct {
		absExec *abstracts.Executor
		mng     batch.Manager
		jobName string
	}
	tests := map[string]struct {
		fields      fields
		assertError func(*testing.T, error)
	}{
		"sigterm received": {
			fields: fields{
				absExec: &abstracts.Executor{
					Runner: func() *mock_runmechanisms.MockRunner {
						m := mock_runmechanisms.NewMockRunner(ctrl)
						m.EXPECT().SigtermReceived().Return(true)
						return m
					}(),
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"multiple failed commands": {
			fields: fields{
				absExec: &abstracts.Executor{
					Runner: func() *mock_runmechanisms.MockRunner {
						m := mock_runmechanisms.NewMockRunner(ctrl)
						m.EXPECT().SigtermReceived().Return(false).AnyTimes()
						return m
					}(),
					Msg: func() *mock_logging.MockMessenger {
						m := mock_logging.NewMockMessenger(ctrl)
						m.EXPECT().Error(gomock.Any(), gomock.Eq("job-name"))
						return m
					}(),
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("state.out"), gomock.Any()).Return("error output", errors.New("error message")).Times(3)
					return m
				}(),
				jobName: "job-name",
			},
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "error output")
			},
		},
		"job running": {
			fields: fields{
				absExec: &abstracts.Executor{
					Runner: func() *mock_runmechanisms.MockRunner {
						m := mock_runmechanisms.NewMockRunner(ctrl)
						m.EXPECT().SigtermReceived().Return(false).AnyTimes()
						return m
					}(),
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("state.out"), gomock.Any()).Return("RUNNING", nil).After(
						m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("state.out"), gomock.Any()).Return("RESIZING", nil),
					)
					return m
				}(),
				jobName: "job-name",
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"job completed": {
			fields: fields{
				absExec: &abstracts.Executor{
					Runner: func() *mock_runmechanisms.MockRunner {
						m := mock_runmechanisms.NewMockRunner(ctrl)
						m.EXPECT().SigtermReceived().Return(false).AnyTimes()
						return m
					}(),
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("state.out"), gomock.Any()).Return("COMPLETED", nil).After(
						m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("state.out"), gomock.Any()).Return("REQUEUED", nil),
					)
					return m
				}(),
				jobName: "job-name",
			},
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "completed unexpectedly")
			},
		},
		"job failed": {
			fields: fields{
				absExec: &abstracts.Executor{
					Runner: func() *mock_runmechanisms.MockRunner {
						m := mock_runmechanisms.NewMockRunner(ctrl)
						m.EXPECT().SigtermReceived().Return(false).AnyTimes()
						return m
					}(),
				},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("state.out"), gomock.Any()).Return("SUSPENDED", nil)
					return m
				}(),
				jobName: "job-name",
			},
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "submission unsuccessful")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			e := &executor{
				absExec:   tt.fields.absExec,
				mng:       tt.fields.mng,
				jobName:   tt.fields.jobName,
				sleepTime: 0 * time.Second,
				stateFile: "state.out",
			}
			err := e.waitForRunning()

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func Test_executor_retrieveJobID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	type fields struct {
		absExec *abstracts.Executor
		mng     batch.Manager
		sacct   bool
	}
	tests := map[string]struct {
		fields      fields
		expected    string
		assertError func(*testing.T, error)
	}{
		"failed command": {
			fields: fields{
				absExec: &abstracts.Executor{},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("jobid.out"), gomock.Any()).Return("error output", errors.New("error message"))
					return m
				}(),
				sacct: true,
			},
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "failed to identify job")
			},
		},
		"no output": {
			fields: fields{
				absExec: &abstracts.Executor{},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("jobid.out"), gomock.Any()).Return("", nil)
					return m
				}(),
				sacct: true,
			},
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "no running job")
			},
		},
		"multiline output": {
			fields: fields{
				absExec: &abstracts.Executor{},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("jobid.out"), gomock.Any()).Return("1234\n5678\n", nil)
					return m
				}(),
				sacct: true,
			},
			expected: "1234",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"standard output": {
			fields: fields{
				absExec: &abstracts.Executor{},
				mng: func() *mock_batch.MockManager {
					m := genericBatchMng(ctrl)
					m.EXPECT().FileOutWrapper(gomock.Any(), gomock.Eq("jobid.out"), gomock.Any()).Return("		 1234\n", nil)
					return m
				}(),
				sacct: true,
			},
			expected: "1234",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			e := &executor{
				absExec:   tt.fields.absExec,
				mng:       tt.fields.mng,
				sacct:     tt.fields.sacct,
				jobIDFile: "jobid.out",
			}

			got, err := e.retrieveJobID()

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.expected != "" {
				assert.Equal(t, tt.expected, got)
			}
		})
	}
}

func Test_executor_constructStateCmd(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	t.Run("sacct command", func(t *testing.T) {
		e := &executor{
			mng:     genericBatchMng(ctrl),
			jobName: "test",
			sacct:   true,
		}
		assert.Contains(t, e.constructStateCommand(), "sacct --name=test --noheader --format=state")
	})

	t.Run("squeue command", func(t *testing.T) {
		e := &executor{
			mng: func() *mock_batch.MockManager {
				m := mock_batch.NewMockManager(ctrl)
				m.EXPECT().UserArgs().Return("--args testing -N1")
				m.EXPECT().StateCmd().Return("squeue")
				return m
			}(),
			jobName: "test",
		}
		assert.Equal(t, e.constructStateCommand(), `squeue --name=test --noheader --states=all --Format=State`)
	})

	t.Run("sacct json", func(t *testing.T) {
		e := &executor{
			mng:       genericBatchMng(ctrl),
			jobName:   "test",
			sacct:     true,
			sacctJSON: true,
		}
		assert.Contains(t, e.constructStateCommand(), "--json")
	})

	t.Run("parse clusters", func(t *testing.T) {
		e := &executor{
			mng: func() *mock_batch.MockManager {
				m := mock_batch.NewMockManager(ctrl)
				m.EXPECT().UserArgs().Return("--clusters=development -N1")
				m.EXPECT().StateCmd().Return("squeue")
				return m
			}(),
			jobName: "test",
		}
		assert.Contains(t, e.constructStateCommand(), "--clusters=development")
	})

	t.Run("parse short arg", func(t *testing.T) {
		e := &executor{
			mng: func() *mock_batch.MockManager {
				m := mock_batch.NewMockManager(ctrl)
				m.EXPECT().UserArgs().Return("-M dev -N1")
				m.EXPECT().StateCmd().Return("squeue")
				return m
			}(),
			jobName: "test",
		}
		assert.Contains(t, e.constructStateCommand(), "-M dev")
	})

	t.Run("user defined arguments", func(t *testing.T) {
		t.Setenv(envkeys.UserEnvPrefix+envkeys.SchedulerStateArgs, "--clusters=manual")

		e := &executor{
			mng: func() *mock_batch.MockManager {
				m := mock_batch.NewMockManager(ctrl)
				m.EXPECT().UserArgs().Return("-M dev -N1").AnyTimes()
				m.EXPECT().StateCmd().Return("squeue")
				return m
			}(),
			jobName: "test",
		}

		// User provided arguments injected through standard interface.
		assert.NotContains(t, e.constructStateCommand(), "--clusters=manual")
	})

	t.Run("FF disable parse short arg", func(t *testing.T) {
		t.Setenv(envkeys.UserEnvPrefix+envkeys.FFDisableAddArgs, "true")

		e := &executor{
			mng: func() *mock_batch.MockManager {
				m := mock_batch.NewMockManager(ctrl)
				m.EXPECT().UserArgs().Return("-M dev -N1").AnyTimes()
				m.EXPECT().StateCmd().Return("squeue")
				return m
			}(),
			jobName: "test",
		}
		assert.NotContains(t, e.constructStateCommand(), "--clusters=manual")
	})
}

func Test_executor_constructExitCodeCommand(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	m := mock_batch.NewMockManager(ctrl)
	m.EXPECT().UserArgs().Return("-N1").AnyTimes()
	m.EXPECT().StateCmd().Return("test").AnyTimes()

	t.Run("sacct", func(t *testing.T) {
		e := &executor{
			mng:     m,
			jobName: "test",
			sacct:   true,
		}
		assert.Contains(t, e.constructExitCodeCommand(), "--format=ExitCode")
	})

	t.Run("verify squeue", func(t *testing.T) {
		e := &executor{
			mng:     m,
			jobName: "test",
		}
		assert.Contains(t, e.constructExitCodeCommand(), "--Format=exit_code")
	})

	t.Run("sacct json", func(t *testing.T) {
		e := &executor{
			mng:       m,
			jobName:   "test",
			sacct:     true,
			sacctJSON: true,
		}
		assert.Contains(t, e.constructExitCodeCommand(), "--json")
	})

}

func Test_executor_parseSacctState(t *testing.T) {
	type fields struct {
		sacctJSON bool
	}
	tests := map[string]struct {
		fields   fields
		out      string
		expected string
	}{
		"valid json (slurm 24.11)": {
			out: `{
	"jobs": [{
		"derived_exit_code": {
			"status": [
				"ERROR"
			],
			"return_code": {
				"set": true,
				"infinite": false,
				"number": 42
			}
		},
		"job_id": 5678,
		"name": "ci-1234",
		"state": {
			"current": [
				"FAILED"
			]
		}
	}]
}`,
			fields: fields{
				sacctJSON: true,
			},
			expected: jobFailed.String(),
		},
		"empty jobs": {
			out: `{"jobs": [{}]}`,
			fields: fields{
				sacctJSON: true,
			},
			expected: jobUnknown.String(),
		},
		"empty json": {
			out: `{}`,
			fields: fields{
				sacctJSON: true,
			},
			expected: jobUnknown.String(),
		},
		"missing state": {
			out: `{
	"jobs": [{
		"derived_exit_code": {
			"return_code": {
				"set": true,
				"infinite": false,
				"number": 42
			}
		},
		"job_id": 5678,
		"name": "ci-1234",
		"state": {}
	}]
}`,
			fields: fields{
				sacctJSON: true,
			},
			expected: jobUnknown.String(),
		},
		"completed (slurm 24.11)": {
			out: `    COMPLETED
 COMPLETED
 COMPLETED`,
			expected: jobCompleted.String(),
		},
		"failed (slurm 24.11)": {
			out: `    FAILED
    FAILED
 COMPLETED`,
			expected: jobFailed.String(),
		},
		"missing output": {
			out:      "",
			expected: "",
		},
		"invalid json": {
			out: `{"jobs": [`,
			fields: fields{
				sacctJSON: true,
			},
			expected: jobUnknown.String(),
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			e := &executor{
				absExec: &abstracts.Executor{
					Msg: logging.NewMessenger(),
				},
				sacctJSON: tt.fields.sacctJSON,
			}

			got := e.parseSacctState(tt.out)
			assert.Equal(t, tt.expected, got)
		})
	}
}
