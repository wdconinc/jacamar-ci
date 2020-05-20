package bash

import (
	"os/exec"
	"testing"

	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_authuser"
)

type bashTests struct {
	script string
	auth   *mock_authuser.MockAuthorized

	assertError   func(*testing.T, error)
	assertCommand func(*testing.T, *exec.Cmd)
}
