package cobalt

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/executors"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_batch"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_runmechanisms"
)

type cobaltTests struct {
	files []string
	log   string

	mng *mock_batch.MockManager // batch
	run *mock_runmechanisms.MockRunner
	msg *mock_logging.MockMessenger

	prepare func(t *testing.T, s string)

	assertError func(t *testing.T, err error)
	assertSlice func(t *testing.T, s []string)
}

func TestExecutor_Cleanup(t *testing.T) {
	e := NewExecutor(&executors.AbstractExecutor{})
	err := e.Cleanup()
	assert.Nil(t, err, "Cleanup successfully skipped")
}
