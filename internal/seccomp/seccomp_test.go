package seccomp

import (
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_configure"
)

var runC, cfgC arguments.ConcreteArgs

func TestEstablish(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	stdSetuid := mock_configure.NewMockConfigurer(ctrl)
	stdSetuid.EXPECT().Auth().Return(configure.Auth{
		Downscope: "setuid",
	}).AnyTimes()
	stdSetuid.EXPECT().General().Return(configure.General{}).AnyTimes()

	stdSudo := mock_configure.NewMockConfigurer(ctrl)
	stdSudo.EXPECT().Auth().Return(configure.Auth{
		Downscope: "sudo",
	}).AnyTimes()
	stdSudo.EXPECT().General().Return(configure.General{}).AnyTimes()

	seccompDisabled := mock_configure.NewMockConfigurer(ctrl)
	seccompDisabled.EXPECT().Auth().Return(configure.Auth{
		Downscope: "setuid",
		Seccomp: configure.Seccomp{
			Disabled: true,
		},
	}).AnyTimes()
	seccompDisabled.EXPECT().General().Return(configure.General{}).AnyTimes()

	blockList := mock_configure.NewMockConfigurer(ctrl)
	blockList.EXPECT().Auth().Return(configure.Auth{
		Downscope: "setuid",
		Seccomp: configure.Seccomp{
			BlockCalls: []string{
				"ioctl",
				"sethostname",
				"sendfile",
			},
		},
	}).AnyTimes()
	blockList.EXPECT().General().Return(configure.General{}).AnyTimes()

	cobaltExec := mock_configure.NewMockConfigurer(ctrl)
	cobaltExec.EXPECT().Auth().Return(configure.Auth{
		Downscope: "setuid",
	}).AnyTimes()
	cobaltExec.EXPECT().General().Return(configure.General{
		Executor: "cobalt",
	}).AnyTimes()

	type args struct {
		c   arguments.ConcreteArgs
		cfg configure.Configurer
	}
	tests := map[string]struct {
		args  args
		wantR Rules
	}{
		"standard rules enforced for setuid": {
			args: args{
				c:   runC,
				cfg: stdSetuid,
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
				c:   cfgC,
				cfg: stdSudo,
			},
			wantR: Rules{},
		},
		"global disabled identified": {
			args: args{
				c:   cfgC,
				cfg: seccompDisabled,
			},
			wantR: Rules{
				disabled: true,
			},
		},
		"duplicate blocked syscalls removed": {
			args: args{
				c:   cfgC,
				cfg: blockList,
			},
			wantR: Rules{
				blocked: []string{
					"ioctl",
					"sethostname",
					"sendfile",
				},
			},
		},
		"cobalt executor with setuid": {
			args: args{
				c:   runC,
				cfg: cobaltExec,
			},
			wantR: Rules{},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			gotR := Establish(tt.args.c, tt.args.cfg)

			assert.Equal(t, tt.wantR, gotR)
		})
	}
}

func Test_cobaltSetuidException(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	shellExec := mock_configure.NewMockConfigurer(ctrl)
	shellExec.EXPECT().General().Return(configure.General{
		Executor: "shell",
	}).Times(1)

	cobaltExec := mock_configure.NewMockConfigurer(ctrl)
	cobaltExec.EXPECT().General().Return(configure.General{
		Executor: "cobalt",
	}).Times(2)

	type args struct {
		c   arguments.ConcreteArgs
		cfg configure.Configurer
	}
	tests := map[string]struct {
		args args
		want bool
	}{
		"shell executor": {
			args: args{
				c:   runC,
				cfg: shellExec,
			},
			want: false,
		},
		"cobalt executor step_script": {
			args: args{
				c:   runC,
				cfg: cobaltExec,
			},
			want: true,
		},
		"cobalt executor config stage": {
			args: args{
				c:   cfgC,
				cfg: cobaltExec,
			},
			want: false,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := cobaltSetuidException(tt.args.c, tt.args.cfg); got != tt.want {
				t.Errorf("cobaltSetuidException() = %v, want %v", got, tt.want)
			}
		})
	}
}

func init() {
	runC = arguments.ConcreteArgs{
		Run: &arguments.RunCmd{
			Stage: "step_script",
		},
	}

	cfgC = arguments.ConcreteArgs{
		Config: &arguments.ConfigCmd{
			Configuration: "/some/file/config.toml",
		},
	}
}
