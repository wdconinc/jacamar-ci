package utils

import (
	"testing"

	"github.com/golang/mock/gomock"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_logging"
)

type utilsTests struct {
	c       arguments.ConcreteArgs
	scanner func(*int) error

	assertError   func(*testing.T, error)
	assertResults func(*testing.T, arguments.ConcreteArgs)
}

func TestRun(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	m := mock_logging.NewMockMessenger(ctrl)
	m.EXPECT().Error("input required at this time").Times(1)
	m.EXPECT().Error("invalid target URL provided: insecure host URL (http://gitlab.example.com) detected")

	msg = m
	errExit = func() {}
	successExit = func() {}

	tests := map[string]utilsTests{
		"unsupported subcommand, default enforced": {
			c: arguments.ConcreteArgs{},
		},
		"error encountered during env": {
			c: arguments.ConcreteArgs{
				EnvCmd: &arguments.EnvCmd{},
			},
		},
		"error encountered during gitlab-report": {
			c: arguments.ConcreteArgs{
				ReportGitLabCmd: &arguments.ReportGitLabCmd{
					TargetGitLabURL: "http://gitlab.example.com",
				},
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			Run(tt.c)
		})
	}
}
