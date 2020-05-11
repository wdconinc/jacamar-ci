package cobalt

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks"
)

type cobaltTests struct {
	files []string
	log   string

	mng *mocks.MockManager // batch
	run *mocks.MockRunMechanism

	prepare func(t *testing.T, s string)

	assertError func(t *testing.T, err error)
	assertSlice func(t *testing.T, s []string)
}

func TestExecutor_Cleanup(t *testing.T) {
	err := (&executor{}).Cleanup()
	assert.Nil(t, err, "Cleanup successfully skipped")
}
