package runmechanisms

import (
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/logging"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_command"
	"go.uber.org/mock/gomock"
)

func Test_AllowedImage(t *testing.T) {
	tests := map[string]struct {
		imageName    string
		defaultImage string
		allowlist    []string

		assertErr func(*testing.T, error)
	}{
		"no images": {
			assertErr: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "missing user image")
			},
		},
		"image allowed": {
			imageName: "registry.example.com/group/test:latest",
			allowlist: []string{
				`^registry.example.com\default/image:.*$`,
				`^registry.example.com\/group/.*$`,
			},
			assertErr: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"image not allowed": {
			imageName: "example.io/os:latest",
			allowlist: []string{
				`^registry.example.com\default/image:.*$`,
				`^registry.example.com\/group/.*$`,
			},
			assertErr: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "user defined image not allowed")
			},
		},
		"empty list": {
			imageName: "registry.example.com/group/test:latest",
			assertErr: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := AllowedImage(tt.imageName, tt.defaultImage, tt.allowlist, logging.NewMessenger())

			tt.assertErr(t, err)
		})
	}
}

func Test_FileOutput(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tests := map[string]struct {
		filename string
		stdin    string
		cmdr     command.Commander

		want    string
		wantErr bool
	}{
		"output on error": {
			filename: func() string {
				f := t.TempDir() + "error.out"
				_ = os.WriteFile(f, []byte("test"), 0700)
				return f
			}(),
			cmdr: func() *mock_command.MockCommander {
				m := mock_command.NewMockCommander(ctrl)
				m.EXPECT().ReturnOutput(gomock.Any()).Return("error output", errors.New("error message"))
				return m
			}(),
			want:    "test",
			wantErr: true,
		},
		"no output": {
			filename: t.TempDir() + "missing.out",
			cmdr: func() *mock_command.MockCommander {
				m := mock_command.NewMockCommander(ctrl)
				m.EXPECT().ReturnOutput(gomock.Any()).Return("", errors.New("error message"))
				return m
			}(),
			want:    "",
			wantErr: true,
		},
		"output on success": {
			filename: func() string {
				f := t.TempDir() + "success.out"
				_ = os.WriteFile(f, []byte("test"), 0700)
				return f
			}(),
			cmdr: func() *mock_command.MockCommander {
				m := mock_command.NewMockCommander(ctrl)
				m.EXPECT().ReturnOutput(gomock.Any()).Return("", nil)
				return m
			}(),
			want:    "test",
			wantErr: false,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := FileOutput(tt.filename, tt.stdin, tt.cmdr)
			if (err != nil) != tt.wantErr {
				t.Errorf("FileOutput() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("FileOutput() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_RuntimePrep(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tests := map[string]struct {
		cmdr       command.Commander
		prepScript string

		assertErr func(*testing.T, error)
	}{
		"no script": {
			assertErr: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"script error": {
			prepScript: t.TempDir() + "/prep.bash",
			cmdr: func() command.Commander {
				m := mock_command.NewMockCommander(ctrl)
				m.EXPECT().ReturnOutput(gomock.Any()).Return("script error", errors.New("error message"))
				return m
			}(),
			assertErr: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "script error")
			},
		},
		"script success": {
			prepScript: t.TempDir() + "/prep.bash",
			cmdr: func() command.Commander {
				m := mock_command.NewMockCommander(ctrl)
				m.EXPECT().ReturnOutput(gomock.Any()).Return("script error", nil)
				return m
			}(),
			assertErr: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := RuntimePrep(tt.cmdr, tt.prepScript)

			tt.assertErr(t, err)
		})
	}
}
