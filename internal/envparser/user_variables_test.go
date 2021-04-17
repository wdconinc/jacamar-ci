package envparser

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTrustJobToken(t *testing.T) {
	t.Run("verify CI_JOB_TOKEN retrieved", func(t *testing.T) {
		os.Setenv("TRUSTED_CI_JOB_TOKEN", "T0k3n")
		defer os.Unsetenv("TRUSTED_CI_JOB_TOKEN")

		got := TrustJobToken()
		assert.Equal(t, "T0k3n", got)
	})
}
