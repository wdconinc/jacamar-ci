package utils

import (
	"os/user"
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

	u, _ := user.Current()

	m := mock_logging.NewMockMessenger(ctrl)
	// env
	m.EXPECT().Error("input required at this time")
	m.EXPECT().Stdout(u.HomeDir + "/.test")
	// report-gitlab
	m.EXPECT().Error("invalid target URL provided: insecure host URL (http://gitlab.example.com) detected")
	// report-github
	m.EXPECT().Notify("Generating status report for GitHub")
	m.EXPECT().Error("invalid job status encountered: test")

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
		"error encountered during github-report": {
			c: arguments.ConcreteArgs{
				ReportGitHubCmd: &arguments.ReportGitHubCmd{
					JobStatus: "test",
				},
			},
		},
		"resolve env": {
			c: arguments.ConcreteArgs{
				EnvCmd: &arguments.EnvCmd{
					Input: "$HOME/.test",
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
