package preparations

import (
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/executors"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_logging"
)

type prepTests struct {
	c       arguments.ConcreteArgs
	ae      *executors.AbstractExecutor
	code    int
	message string
	msg     logging.Messenger

	reqBool        bool
	assertError    func(*testing.T, error)
	assertAbstract func(*testing.T, *executors.AbstractExecutor)
}

func TestConcreteArgs_stageConfig(t *testing.T) {
	tests := map[string]prepTests{
		"expect config_exec configuration": {
			c: arguments.ConcreteArgs{
				Config: &arguments.ConfigCmd{},
			},
			assertAbstract: func(t *testing.T, ae *executors.AbstractExecutor) {
				assert.Equal(t, ae.Stage, "config_exec")
			},
		},
		"expected prepare_exec configuration": {
			c: arguments.ConcreteArgs{
				Prepare: &arguments.PrepareCmd{},
			},
			assertAbstract: func(t *testing.T, ae *executors.AbstractExecutor) {
				assert.Equal(t, ae.Stage, "prepare_exec")
			},
		},
		"expect run_exec configuration": {
			c: arguments.ConcreteArgs{
				Run: &arguments.RunCmd{
					Stage:  "stage_name",
					Script: "script.bash",
				},
			},
			assertAbstract: func(t *testing.T, ae *executors.AbstractExecutor) {
				assert.Equal(t, ae.Stage, "stage_name")
				assert.Equal(t, ae.ScriptPath, "script.bash")
			},
		},
		"expected cleanup_exec configuration": {
			c: arguments.ConcreteArgs{
				Cleanup: &arguments.CleanupCmd{},
			},
			assertAbstract: func(t *testing.T, ae *executors.AbstractExecutor) {
				assert.Equal(t, ae.Stage, "cleanup_exec")
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			ae := &executors.AbstractExecutor{}
			StageConfig(ae, tt.c)

			if tt.assertAbstract != nil {
				tt.assertAbstract(t, ae)
			}
		})
	}
}

func mockUndefinedCfg(ctrl *gomock.Controller) *mock_configure.MockConfigurer {
	m := mock_configure.NewMockConfigurer(ctrl)
	m.EXPECT().General().Return(configure.General{})
	return m
}

func mockShellCfg(ctrl *gomock.Controller) *mock_configure.MockConfigurer {
	m := mock_configure.NewMockConfigurer(ctrl)
	m.EXPECT().General().Return(configure.General{
		Executor: "Shell ",
	})
	return m
}

func Test_NewExecutor(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tests := map[string]prepTests{
		"undefined executor results in job error": {
			ae: &executors.AbstractExecutor{
				Cfg: mockUndefinedCfg(ctrl),
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unrecognized executor type defined in configuration")
			},
		},
		"shell executor defined, spaces and upper-case": {
			ae: &executors.AbstractExecutor{
				Cfg: mockShellCfg(ctrl),
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := NewExecutor(tt.ae)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func Test_StateReq(t *testing.T) {
	// Maintaining the state of an authorized user as well as job specific configurations
	// is vita. We need enforce the mechanisms used to determine if state is required.

	tests := map[string]prepTests{
		"config_exec stage": {
			c: arguments.ConcreteArgs{
				Config: &arguments.ConfigCmd{},
			},
			reqBool: false,
		},
		"prepare_exec stage": {
			c: arguments.ConcreteArgs{
				Prepare: &arguments.PrepareCmd{},
			},
			reqBool: true,
		},
		"run_exec stage": {
			c: arguments.ConcreteArgs{
				Run: &arguments.RunCmd{},
			},
			reqBool: true,
		},
		"cleanup_exec stage, no configuration": {
			c: arguments.ConcreteArgs{
				Cleanup: &arguments.CleanupCmd{},
			},
			reqBool: true,
		},
		"cleanup_exec stage, configuration defined": {
			c: arguments.ConcreteArgs{
				Cleanup: &arguments.CleanupCmd{
					Configuration: "some.toml",
				},
			},
			reqBool: false,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := StateReq(tt.c)

			assert.Equal(t, tt.reqBool, got, "expected state?")
		})
	}
}

func TestStdError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	m := mock_logging.NewMockMessenger(ctrl)
	m.EXPECT().Stderr("Error encountered during job: %s", "cleanup").Times(1)
	m.EXPECT().Stderr("Error encountered during job: %s", "config").Times(1)
	m.EXPECT().Warn("Error encountered during job: %s", "prepare").Times(1)
	m.EXPECT().Warn("Error encountered during job: %s", "run").Times(1)

	tests := map[string]prepTests{
		"error encountered during cleanup": {
			c: arguments.ConcreteArgs{
				Cleanup: &arguments.CleanupCmd{},
			},
			message: "cleanup",
			msg:     m,
		},
		"error encountered during run": {
			c: arguments.ConcreteArgs{
				Run: &arguments.RunCmd{},
			},
			message: "run",
			msg:     m,
		},
		"error encountered during prepare": {
			c: arguments.ConcreteArgs{
				Prepare: &arguments.PrepareCmd{},
			},
			message: "prepare",
			msg:     m,
		},
		"error encountered during config": {
			c: arguments.ConcreteArgs{
				Config: &arguments.ConfigCmd{},
			},
			message: "config",
			msg:     m,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			StdError(tt.c, tt.code, tt.message, tt.msg)
		})
	}
}
