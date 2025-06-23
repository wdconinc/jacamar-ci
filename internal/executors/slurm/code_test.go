package slurm

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"gitlab.com/ecp-ci/jacamar-ci/internal/abstracts"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_batch"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_logging"
)

func Test_executor_retrieveJobState(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tests := map[string]struct {
		mng         *mock_batch.MockManager
		msg         *mock_logging.MockMessenger
		expected    string
		debug       bool
		assertError func(*testing.T, error)
	}{
		"command error": {
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return("", errors.New("error message"))
				return m
			}(),
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"empty response": {
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return("", nil)
				return m
			}(),
			expected: "UNKNOWN",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"shared name": {
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return("NODE_FAIL\nCOMPLETED\nCOMPLETED", nil)
				return m
			}(),
			expected: "NODE_FAIL",
		},

		"clean string": {
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return("CANCELLED+", nil)
				return m
			}(),
			expected: "CANCELLED",
		},

		"short oom": {
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return("OOM", nil)
				return m
			}(),
			expected: "OUT_OF_MEMORY",
		},

		"running logout": {
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return("  DL\nlogout", nil)
				return m
			}(),
			expected: "DEADLINE",
		},

		"logout only": {
			mng: func() *mock_batch.MockManager {
				m := genericBatchMng(ctrl)
				m.EXPECT().FileOutWrapper(gomock.Any(), "state.out", gomock.Any()).Return("logout", nil)
				return m
			}(),
			expected: "UNKNOWN",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			e := &executor{
				absExec: &abstracts.Executor{
					Msg: tt.msg,
				},
				mng:       tt.mng,
				stateFile: "state.out",
				debug:     tt.debug,
			}

			got, err := e.retrieveJobState()

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.expected != "" {
				assert.Equal(t, tt.expected, got.String())
			}
		})
	}
}
