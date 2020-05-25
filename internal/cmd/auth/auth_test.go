package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
)

func Test_jacamarCmd(t *testing.T) {
	tests := []struct {
		name  string
		auth  configure.Auth
		stage string
		want  string
	}{
		{
			name: "source script defined in configuration, prepare stage",
			auth: configure.Auth{
				SourceScript: "/ci/profile",
			},
			stage: "prepare",
			want:  "source /ci/profile && exec jacamar prepare",
		}, {
			name: "jacamar path defined, cleanup stage",
			auth: configure.Auth{
				JacamarPath: "/bin",
			},
			stage: "cleanup",
			want:  "exec /bin/jacamar cleanup",
		}, {
			name:  "no configuration, run stage",
			auth:  configure.Auth{},
			stage: "run script sub-stage",
			want:  "exec jacamar run script sub-stage",
		}, {
			name: "source script and path defined, config stage",
			auth: configure.Auth{
				SourceScript: "/ci/profile",
				JacamarPath:  "/bin/jacamar",
			},
			stage: "config",
			want:  "source /ci/profile && exec /bin/jacamar config",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := jacamarCmd(tt.auth, tt.stage)

			assert.Equal(t, tt.want, got)
		})
	}
}
