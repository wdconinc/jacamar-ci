package slurm

import (
	"errors"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_batch"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_runmechanisms"
)

type slurmTests struct {
	stdin   string
	jobid   string
	cmd     string
	timeout time.Duration

	wantErr bool
	mng     *mock_batch.MockManager
	run     *mock_runmechanisms.MockRunMechanism

	assertErrorMsg func(t *testing.T, err error)
}

func TestExecutor_Cleanup(t *testing.T) {
	err := (&executor{}).Cleanup()
	assert.Nil(t, err, "Cleanup successfully skipped")
}

func buildMockSlurm(ctrl *gomock.Controller) *mock_runmechanisms.MockRunMechanism {
	m := mock_runmechanisms.NewMockRunMechanism(ctrl)

	// sacct commands
	m.EXPECT().RunReturnOutput(gomock.Eq("sacct 100")).Return("COMPLETED", nil)
	m.EXPECT().RunReturnOutput(gomock.Eq("sacct 200")).Return("CANCELLED", nil)
	pending := m.EXPECT().RunReturnOutput(gomock.Eq("sacct 300")).Return("PENDING", nil).MaxTimes(1)
	running := m.EXPECT().RunReturnOutput(gomock.Eq("sacct 300")).Return("RUNNING", nil).MaxTimes(1).After(pending)
	m.EXPECT().RunReturnOutput(gomock.Eq("sacct 300")).Return("COMPLETED", nil).After(running)
	m.EXPECT().RunReturnOutput(gomock.Eq("sacct 600")).Return("", errors.New("failed sacct command"))
	m.EXPECT().RunReturnOutput(gomock.Eq("sacct 700")).Return("COMPLETING", nil).AnyTimes()
	m.EXPECT().RunReturnOutput(gomock.Eq("sacct 999")).Return("", nil)

	return m
}

// sbatch (https://slurm.schedmd.com/sbatch.html) interaction testing
func Test_Mock_Sbatch(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	//m := buildMockSlurm(ctrl)

	//tests := map[string]slurmTests{}
}

// scancel (https://slurm.schedmd.com/scancel.html) interaction testing
func Test_Mock_Scancel(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	m := mock_runmechanisms.NewMockRunMechanism(ctrl)
	m.EXPECT().RunReturnOutput(gomock.Eq("scancel 100")).Return("", nil)
	m.EXPECT().RunReturnOutput(gomock.Eq("scancel 600")).Return("scancel: error: No job identification provided", errors.New("error"))
	m.EXPECT().RunReturnOutput(gomock.Eq("scancel 999")).Return("", nil)

	tests := map[string]slurmTests{
		"scancel successful command": {
			jobid:   "100",
			cmd:     "scancel",
			run:     m,
			wantErr: false,
		},
		"sacct failed command": {
			jobid:   "600",
			cmd:     "scancel",
			run:     m,
			wantErr: true,
			assertErrorMsg: func(t *testing.T, err error) {
				assert.Equal(t, "scancel: error: No job identification provided", err.Error())
			},
		},
		"scancel no return": {
			jobid:   "999",
			cmd:     "scancel",
			run:     m,
			wantErr: false,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := cancelJob(tt.cmd, tt.jobid, tt.run)

			assert.Equal(t, tt.wantErr, (err != nil), "cancelJob() error")

			if tt.assertErrorMsg != nil {
				tt.assertErrorMsg(t, err)
			}
		})
	}
}
