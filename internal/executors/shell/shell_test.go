package shell

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/executors"
)

func TestExecutor_Cleanup(t *testing.T) {
	e := NewExecutor(&executors.AbstractExecutor{})
	err := e.Cleanup()
	assert.Nil(t, err, "Cleanup successfully skipped")
}
