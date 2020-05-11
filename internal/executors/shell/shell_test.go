package shell

import (
	"testing"

	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks"
)

type slurmTests struct {
	run *mocks.MockRunMechanism

	assertError func(t *testing.T, err error)
}
