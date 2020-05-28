package runmechanisms

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_CloneValues(t *testing.T) {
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

func Test_NewAbsMech(t *testing.T) {
	t.Run("enforce new abstract mechanism (expected) default behavior", func(t *testing.T) {
		done := make(chan struct{})
		a := NewAbsMech(done)

		assert.True(t, a.ManageSig, "ManageSig expected default is true")
		assert.False(t, a.NotifyChild, "NotifyChild expected default is false")
		assert.False(t, a.TermCaptured, "TermCaptured expected default is false")
	})
}
