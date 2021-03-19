package seccomp

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
)

func TestEstablish(t *testing.T) {
	type args struct {
		cfg configure.Auth
	}
	tests := map[string]struct {
		args  args
		wantR Rules
	}{
		"standard rules enforced for setuid": {
			args: args{
				cfg: configure.Auth{
					Downscope: "setuid",
				},
			},
			wantR: Rules{
				disabled: false,
				blocked: []string{
					"ioctl",
				},
			},
		},
		"standard rules enforces for sudo": {
			args: args{
				cfg: configure.Auth{
					Downscope: "sudo",
				},
			},
			wantR: Rules{},
		},
		"global disabled identified": {
			args: args{
				cfg: configure.Auth{
					Seccomp: configure.Seccomp{
						Disabled: true,
					},
				},
			},
			wantR: Rules{
				disabled: true,
			},
		},
		"duplicate blocked syscalls removed": {
			args: args{
				cfg: configure.Auth{
					Downscope: "setuid",
					Seccomp: configure.Seccomp{
						BlockCalls: []string{
							"ioctl",
							"sethostname",
							"sendfile",
						},
					},
				},
			},
			wantR: Rules{
				blocked: []string{
					"ioctl",
					"sethostname",
					"sendfile",
				},
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			gotR := Establish(tt.args.cfg)

			assert.Equal(t, tt.wantR, gotR)
		})
	}
}
