package ulimit

import (
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
)

func Test_UserManage(t *testing.T) {
	tests := map[string]struct {
		gen          configure.General
		assertLimits func(t *testing.T)
	}{
		"no changes": {
			gen: configure.General{
				DisableLimitMods: true,
			},
		},
		"stack size": {
			gen: configure.General{},
			assertLimits: func(t *testing.T) {
				rl := syscall.Rlimit{}
				err := syscall.Getrlimit(syscall.RLIMIT_STACK, &rl)
				assert.NoError(t, err, "Getrlimit")
				assert.Equal(t, rl.Cur, rl.Max, "cur == max")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			UserManage(tt.gen, logging.NewMessenger())

			if tt.assertLimits != nil {
				tt.assertLimits(t)
			}
		})
	}
}
