package auth

import (
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_logging"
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

// All *Error functions realize very basic test cases on simply function. They are only
// here to enforce the desired functionality in avoiding exposing unknown error messages to the CI users.
func Test_ErrorMessages(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	clean := arguments.ConcreteArgs{
		Cleanup: &arguments.CleanupCmd{},
	}
	config := arguments.ConcreteArgs{
		Config: &arguments.ConfigCmd{},
	}

	errMsg := errors.New("full error message")

	m := mock_logging.NewMockMessenger(ctrl)
	// jobCtxError
	m.EXPECT().Stderr(
		gomock.Any(),
		gomock.Eq("unable to identify job context, please verify configuration/deployment"),
	).Times(1)
	m.EXPECT().Stderr(
		gomock.Any(),
		gomock.Eq("error during JobContext() process, full error message"),
	).Times(1)
	// authError
	m.EXPECT().Stderr(
		gomock.Any(),
		gomock.Eq("you are current unauthorized to use this runner"),
	).Times(1)
	m.EXPECT().Stderr(
		gomock.Any(),
		gomock.Eq("error during NewValidUser() process, full error message"),
	).Times(1)
	// runMechError
	m.EXPECT().Stderr(
		gomock.Any(),
		gomock.Eq("error during runMechanism() creation full error message"),
	).Times(1)
	m.EXPECT().Stderr(
		gomock.Any(),
		gomock.Eq("error encountered while attempting to initialize runner mechanism"),
	).Times(1)
	// brokerError
	m.EXPECT().Stderr(
		gomock.Any(),
		gomock.Eq("error during broker service configuration, full error message"),
	).Times(1)
	m.EXPECT().Stderr(
		gomock.Any(),
		gomock.Eq("error encountered while configuring support for broker service"),
	).Times(1)

	t.Run("jobCtxError - cleanup phase error, complete message",
		func(t *testing.T) {
			jobCtxError(clean, m, errMsg)
		})
	t.Run("jobCtxError - non-cleanup phase error, protected message",
		func(t *testing.T) {
			jobCtxError(config, m, errMsg)
		})
	t.Run("authError - cleanup phase error, complete message",
		func(t *testing.T) {
			authError(clean, m, errMsg)
		})
	t.Run("authError - non-cleanup phase error, protected message",
		func(t *testing.T) {
			authError(config, m, errMsg)
		})
	t.Run("runMechError - cleanup phase error, complete message",
		func(t *testing.T) {
			runMechError(clean, m, errMsg)
		})
	t.Run("runMechError - non-cleanup phase error, protected message",
		func(t *testing.T) {
			runMechError(config, m, errMsg)
		})
	t.Run("brokerError - cleanup phase error, complete message",
		func(t *testing.T) {
			brokerError(clean, m, errMsg)
		})
	t.Run("brokerError - non-cleanup phase error, protected message",
		func(t *testing.T) {
			brokerError(config, m, errMsg)
		})
}
