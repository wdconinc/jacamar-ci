package rules

import (
	"testing"

	"github.com/stretchr/testify/assert"

	jacamartst "gitlab.com/ecp-ci/jacamar-ci/tools/jacamar-testing"
)

func runFuzzTest(f *testing.F, tag string) {
	for _, v := range jacamartst.UnencodedFuzzStr() {
		f.Add(v)
	}

	f.Fuzz(func(t *testing.T, substring string) {
		v := NewValidator()
		err := v.Var(substring, tag)
		assert.Error(t, err, substring)
	})
}

//

func Fuzz_checkAuthToken(f *testing.F) {
	runFuzzTest(f, "authToken")
}

func Fuzz_checkDirectory(f *testing.F) {
	runFuzzTest(f, "directory")
}

func Fuzz_checkGitLabToken(f *testing.F) {
	runFuzzTest(f, "gitlabToken")
}

func Fuzz_checkJWT(f *testing.F) {
	runFuzzTest(f, "jwt")
}

func Fuzz_checkCustomUserKey(f *testing.F) {
	runFuzzTest(f, "customUserKey")
}

func Fuzz_checkUsername(f *testing.F) {
	runFuzzTest(f, "username")
}

func Fuzz_checkRunnerShort(f *testing.F) {
	runFuzzTest(f, "runnerShort")
}
