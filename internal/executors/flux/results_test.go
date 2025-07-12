package flux

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"gitlab.com/ecp-ci/jacamar-ci/internal/abstracts"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_batch"
)

func Test_executor_retrieveJobDetails(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tests := map[string]struct {
		mng           *mock_batch.MockManager
		assertError   func(*testing.T, error)
		assertDetails func(*testing.T, JobDetails)
	}{
		"failed command": {
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return("", errors.New("error msg"))
				return m
			}(),
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "unable to obtain job details")
			},
		},
		"empty output": {
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return("", nil)
				return m
			}(),
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "unable to parse jobs output")
			},
		},
		"multiple jobs": {
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return(`{"jobs": [{"id":123}, {"id":456}]}`, nil)
				return m
			}(),
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "multiple jobs")
			},
		},
		"no job": {
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return(`{"jobs": []}`, nil)
				return m
			}(),
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "no job found")
			},
		},
		"job timeout": {
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return(`{"jobs": [{"id":123,"result":"TIMEOUT"}]}`, nil)
				return m
			}(),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertDetails: func(t *testing.T, jd JobDetails) {
				assert.Equal(t, ResultTimeout.String(), jd.Result)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := RetrieveJobDetails(
				&abstracts.Executor{},
				tt.mng,
				"ci-test_job",
				"flux jobs",
				"state.out",
			)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertDetails != nil {
				tt.assertDetails(t, got)
			}
		})
	}
}
