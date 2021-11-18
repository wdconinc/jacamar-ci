//go:build linux
// +build linux

package seccomp

import (
	"testing"

	libseccomp "github.com/seccomp/libseccomp-golang"
	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
)

func Test_generate(t *testing.T) {
	type args struct {
		opt configure.Options
	}
	tests := map[string]struct {
		args  args
		wantR rules
	}{
		"standard rules enforced for setuid": {
			args: args{
				opt: configure.Options{
					Auth: configure.Auth{
						Downscope: "setuid",
					},
				},
			},
			wantR: rules{
				setuid:        true,
				defaultAction: allowAct,
				calls:         make(map[string]libseccomp.ScmpAction),
			},
		},
		"standard rules enforced for block by default": {
			args: args{
				opt: configure.Options{
					Auth: configure.Auth{
						Downscope: "setuid",
						Seccomp: configure.Seccomp{
							BlockAll: true,
						},
					},
				},
			},
			wantR: rules{
				setuid:        true,
				defaultAction: blockAct,
				calls:         make(map[string]libseccomp.ScmpAction),
			},
		},
		"allow rules override block": {
			args: args{
				opt: configure.Options{
					Auth: configure.Auth{
						Downscope: "setuid",
						Seccomp: configure.Seccomp{
							BlockAll: true,
							AllowCalls: []string{
								"read",
							},
							BlockCalls: []string{
								"read",
							},
						},
					},
				},
			},
			wantR: rules{
				setuid:        true,
				defaultAction: blockAct,
				calls: map[string]libseccomp.ScmpAction{
					"read": allowAct,
				},
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			gotR := generate(tt.args.opt)

			assert.Equal(t, tt.wantR, gotR)
		})
	}
}
