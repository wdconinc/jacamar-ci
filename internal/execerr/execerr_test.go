package execerr

import (
	"errors"
	"fmt"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/envparser"
)

func Test_ExecPotentialBuildError(t *testing.T) {
	t.Run("handle nil errors", func(t *testing.T) {
		assert.Nil(t, ExecPotentialBuildError("step_script", nil))
	})
}

func Test_IdentifyExit(t *testing.T) {
	tests := map[string]struct {
		env       envparser.ExecutorEnv
		err       error
		assertGot func(*testing.T, int, string)
	}{
		"standard go errors": {
			err: fmt.Errorf("testing: %w", errors.New("error type")),
			assertGot: func(t *testing.T, i int, s string) {
				assert.Equal(t, i, 1)
				assert.Equal(t, s, "testing: error type")
			},
		},
		"CustomBuildError": {
			err: func() error {
				return CustomBuildError(42, errors.New("error message"))
			}(),
			assertGot: func(t *testing.T, i int, s string) {
				assert.Equal(t, i, 1)
				assert.Equal(t, s, "error message")
			},
		},
		"CustomSysError": {
			err: func() error {
				return CustomSysError(errors.New("error message"))
			}(),
			assertGot: func(t *testing.T, i int, s string) {
				assert.Equal(t, i, 2)
				assert.Equal(t, s, "error message")
			},
		},
		"nested system error": {
			err: func() error {
				return fmt.Errorf("nested: %w", ExecPotentialBuildError("get_sources", errors.New("system")))
			}(),
			assertGot: func(t *testing.T, i int, s string) {
				assert.Equal(t, i, 2)
				assert.Equal(t, s, "nested: system")
			},
		},
		"exec sys error": {
			err: func() error {
				return ExecPotentialBuildError("step_script", errors.New("unknown"))
			}(),
			assertGot: func(t *testing.T, i int, s string) {
				assert.Equal(t, i, 2)
			},
		},
		"exec build error": {
			err: func() error {
				cmd := exec.Command("bash", []string{"-c", "'exit 42"}...)
				_, err := cmd.CombinedOutput()
				return ExecPotentialBuildError("step_script", err)
			}(),
			assertGot: func(t *testing.T, i int, s string) {
				// This error will need modified in the future to support
				// filed based error code handling.
				assert.Equal(t, i, 1)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			code, msg := IdentifyExit(tt.env, tt.err)

			if tt.assertGot != nil {
				tt.assertGot(t, code, msg)
			}
		})
	}
}
