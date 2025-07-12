package validation

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	jacamartst "gitlab.com/ecp-ci/jacamar-ci/tools/jacamar-testing"
)

func Fuzz_NewRunAs(f *testing.F) {
	// This is not a particularly exciting use of fuzzing; however, it
	// is just a starting point as we explore expanding utilization.

	auth := configure.Auth{
		RunAs: configure.RunAs{
			ValidationScript: f.TempDir() + "/script.bash",
			RunAsVariable:    "RUNAS_TARGET",
		},
	}

	for _, v := range jacamartst.UnencodedFuzzStr() {
		f.Add(v)
	}

	f.Fuzz(func(t *testing.T, substring string) {
		t.Setenv(envkeys.UserEnvPrefix+auth.RunAs.RunAsVariable, substring)
		_, err := NewRunAs(auth)
		assert.Error(t, err, substring)
	})
}
