package seccomp

import (
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRules_Enable(t *testing.T) {
	tests := map[string]struct {
		rules   Rules
		wantErr bool
		sysCall func(*testing.T)
	}{
		"rules disabled": {
			rules: Rules{
				disabled: true,
			},
			wantErr: false,
		},
		"rules enabled none defined": {
			wantErr: false,
		},
		"incorrect block target declared": {
			rules: Rules{
				blocked: []string{
					"notasyscall",
				},
			},
			wantErr: true,
		},
		"getpgid blocked": {
			rules: Rules{
				blocked: []string{
					"getpgid",
				},
			},
			wantErr: false,
			sysCall: func(t *testing.T) {
				_, err := syscall.Getpgid(1)
				assert.Error(t, err)
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if err := tt.rules.Enable(); (err != nil) != tt.wantErr {
				t.Errorf("Enable() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.sysCall != nil {
				tt.sysCall(t)
			}
		})
	}
}
