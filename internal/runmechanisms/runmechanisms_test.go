package runmechanisms

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCloneValues(t *testing.T) {
	src := &exec.Cmd{
		Path: "/ci",
		Args: []string{"-a", "-b"},
	}
	tar := &exec.Cmd{}

	t.Run("clone command structure", func(t *testing.T) {
		CloneValues(src, tar)
		assert.Equal(t, *src, *tar, "contents should remain identical")
		assert.True(t, (src != tar), "different pointers")
	})
}
