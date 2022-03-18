package pbs

import (
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/batch"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_authuser"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_batch"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_configure"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_logging"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_runmechanisms"
	tst "gitlab.com/ecp-ci/jacamar-ci/tools/jacamar-testing"
)

// We should mainly rely on Pavilion + Facility/Container to realize more comprehensive
// testing against PBS. Use these tests to ensure we properly handle errors, goroutines,
// and channel communications where possible.

func Test_executor_Run(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	outFile := t.TempDir() + "/job.log"
	passScript := tst.WriteTmpFile(t, "pass_script", `#!/bin/bash

job script contents ...
exit 0
`)

	msg := mock_logging.NewMockMessenger(ctrl)
	msg.EXPECT().Notify("The PBS executor for Jacamar CI is currently under active developments, changes will occur.").AnyTimes()

	run := mock_runmechanisms.NewMockRunner(ctrl)
	run.EXPECT().JobScriptOutput("/working/after_script.bash").Return(nil)
	run.EXPECT().JobScriptOutput("/failing/get_sources.bash").Return(errors.New("error message"))

	qsubCmd := mock_runmechanisms.NewMockRunner(ctrl)
	qsubCmd.EXPECT().JobScriptOutput(
		passScript,
		"qsub -Wblock=true -j eo -o "+outFile+" -N pass -N 12 -A account123",
	).Return(nil)

	qsubMng := mock_batch.NewMockManager(ctrl)
	qsubMng.EXPECT().BatchCmd(
		"-Wblock=true -j eo -o " + outFile + " -N pass -N 12 -A account123",
	).Return(
		"qsub -Wblock=true -j eo -o " + outFile + " -N pass -N 12 -A account123",
	).AnyTimes()
	qsubMng.EXPECT().UserArgs().Return("-N 12 -A account123").AnyTimes()

	type fields struct {
		absExec *executors.AbstractExecutor
		mng     batch.Manager
		outFile string
		jobName string
	}
	tests := map[string]struct {
		fields      fields
		assertError func(*testing.T, error)
	}{
		"working after_script launched locally": {
			fields: fields{
				absExec: &executors.AbstractExecutor{
					Runner:     run,
					ScriptPath: "/working/after_script.bash",
					Stage:      "after_script",
					Msg:        msg,
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"failing get_sources launched locally": {
			fields: fields{
				absExec: &executors.AbstractExecutor{
					Runner:     run,
					ScriptPath: "/failing/get_sources.bash",
					Stage:      "get_sources",
					Msg:        msg,
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"non-existent script path defined": {
			fields: fields{
				absExec: &executors.AbstractExecutor{
					ScriptPath: "/file/does/not/exist.bash",
					Stage:      "step_script",
					Msg:        msg,
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "failed to updated PBS job script: unexpect script detected, only runner generated currently supported")
			},
		},
		"compute job successful": {
			fields: fields{
				absExec: &executors.AbstractExecutor{
					Runner:     qsubCmd,
					ScriptPath: passScript,
					Stage:      "step_script",
					Msg:        msg,
				},
				mng:     qsubMng,
				jobName: "pass",
				outFile: outFile,
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			e := &executor{
				absExec: tt.fields.absExec,
				mng:     tt.fields.mng,
				jobName: tt.fields.jobName,
				outFile: tt.fields.outFile,
			}

			err := e.Run()

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func TestNewExecutor(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := t.TempDir()

	cfg := mock_configure.NewMockConfigurer(ctrl)
	cfg.EXPECT().Batch().Return(configure.Batch{
		NFSTimeout: "5s",
	}).AnyTimes()

	msg := mock_logging.NewMockMessenger(ctrl)
	msg.EXPECT().Warn("No %s variable detected, please check your CI job if this is unexpected.", "SCHEDULER_PARAMETERS")

	auth := mock_authuser.NewMockAuthorized(ctrl)
	auth.EXPECT().CIUser().Return(authuser.UserContext{
		ScriptDir: tempDir,
	}).AnyTimes()

	illegalMsg := mock_logging.NewMockMessenger(ctrl)
	illegalMsg.EXPECT().Warn("Illegal argument detected. Please remove: -o").Times(1)

	tests := map[string]struct {
		ae             *executors.AbstractExecutor
		prepare        func(*testing.T)
		assertError    func(*testing.T, error)
		assertExecutor func(*testing.T, *executor)
	}{
		// We don't need to test for many failure states as we can
		// rely on that the data provided has already been parsed.
		"basic Slurm executor created for non step_script stage": {
			ae: &executors.AbstractExecutor{
				Stage: "after_script",
				Msg:   msg,
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertExecutor: func(t *testing.T, e *executor) {
				assert.NotNil(t, e)
				assert.Equal(t, e.absExec.Stage, "after_script")
			},
		},
		"build Slurm executor for step_script": {
			ae: &executors.AbstractExecutor{
				Auth: auth,
				Cfg:  cfg,
				Env: envparser.ExecutorEnv{
					RequiredEnv: envparser.RequiredEnv{
						JobID: "101",
					},
				},
				Msg:   msg,
				Stage: "step_script",
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertExecutor: func(t *testing.T, e *executor) {
				assert.NotNil(t, e)
				assert.NotNil(t, e.mng)
				assert.Contains(t, e.jobName, "ci-101_")
				assert.Equal(t, tempDir+"/pbs-ci-101.out", e.outFile)
			},
		},
		"illegal argument results in error": {
			ae: &executors.AbstractExecutor{
				Auth: auth,
				Cfg:  cfg,
				Env: envparser.ExecutorEnv{
					RequiredEnv: envparser.RequiredEnv{
						JobID: "101",
					},
				},
				Msg:   illegalMsg,
				Stage: "step_script",
			},
			prepare: func(t *testing.T) {
				t.Setenv(envkeys.UserEnvPrefix+"SCHEDULER_PARAMETERS", "-o /custom/output/file.log")
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "illegal arguments must be addressed before continuing")
			},
			assertExecutor: func(t *testing.T, e *executor) {
				assert.Nil(t, e)
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if tt.prepare != nil {
				tt.prepare(t)
			}

			got, err := NewExecutor(tt.ae)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertExecutor != nil {
				tt.assertExecutor(t, got)
			}
		})
	}
}
