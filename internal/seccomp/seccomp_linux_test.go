package seccomp

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	tst "gitlab.com/ecp-ci/jacamar-ci/tools/jacamar-testing"
)

func TestEstablish(t *testing.T) {
	type args struct {
		opt configure.Options
	}
	tests := map[string]struct {
		args    args
		wantErr func(*testing.T, error)
	}{
		"block default": {
			args: args{
				opt: configure.Options{
					Auth: configure.Auth{
						Downscope: "setuid",
					},
				},
			},
			wantErr: tst.AssertNoError,
		},
		"cobalt exclusion during build ioctl manually blocked": {
			args: args{
				opt: configure.Options{
					General: configure.General{
						Executor: "cobalt",
					},
					Auth: configure.Auth{
						Downscope: "setuid",
						Seccomp: configure.Seccomp{
							BlockCalls: []string{
								"ioctl",
							},
						},
					},
				},
			},
			wantErr: tst.AssertNoError,
		},
		"invalid rule blocked": {
			args: args{
				opt: configure.Options{
					Auth: configure.Auth{
						Downscope: "setuid",
						Seccomp: configure.Seccomp{
							BlockCalls: []string{
								"invalid-call",
							},
						},
					},
				},
			},
			wantErr: func(t *testing.T, err error) {
				assert.EqualError(t, err, `could not resolve name to syscall: "invalid-call"`)
			},
		},
		"assorted allow/block rules": {
			args: args{
				opt: configure.Options{
					Auth: configure.Auth{
						Downscope: "setuid",
						Seccomp: configure.Seccomp{
							BlockCalls: []string{
								"socket",
								"getpid",
							},
							AllowCalls: []string{
								"mmap",
								"lseek",
							},
						},
					},
				},
			},
			wantErr: tst.AssertNoError,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := Establish(tt.args.opt)

			tt.wantErr(t, err)
		})
	}
}
