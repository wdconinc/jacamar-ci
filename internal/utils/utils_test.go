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
