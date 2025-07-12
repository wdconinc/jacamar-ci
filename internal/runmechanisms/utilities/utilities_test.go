package utilities

import (
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_command"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_logging"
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
		"parsing errors": {
			imageName: "registry.example.com/group/test:latest",
			allowlist: []string{`\`},
			assertErr: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "parsing regexp")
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

func Test_ApplicationPath(t *testing.T) {
	tmpDir := t.TempDir()
	tests := map[string]struct {
		tarApp       string
		overridePath string
		assertString func(*testing.T, string)
	}{
		"admin application": {
			tarApp:       "podman",
			overridePath: tmpDir + "/example/podman",
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, s, tmpDir+"/example/podman")
			},
		},
		"admin path-only": {
			tarApp:       "podman",
			overridePath: tmpDir,
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, s, tmpDir+"/podman")
			},
		},
		"fallback": {
			tarApp: "podman-ci-test",
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, s, "/usr/bin/podman-ci-test")
			},
		},
		"lookup": {
			tarApp: "go",
			assertString: func(t *testing.T, s string) {
				assert.Contains(t, s, "go")
				assert.NotContains(t, s, "/usr/bin")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := ApplicationPath(tt.tarApp, tt.overridePath)

			tt.assertString(t, got)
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

func Test_CreateRunScript(t *testing.T) {
	t.Run("create file", func(t *testing.T) {
		tarDir := t.TempDir()
		got := CreateRunScript("/bin/bash", "container run -abc", tarDir+"/script.bash", tarDir, glstages.StepScript, []string{"TEST=CreateRunScript"})

		stat, err := os.Stat(got)
		assert.NoError(t, err)
		assert.Contains(t, stat.Mode().String(), "rwx----")
	})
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

func Test_PrepStdin(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	m := mock_logging.NewMockMessenger(ctrl)
	m.EXPECT().Warn(gomock.Any(), gomock.Any())

	t.Run("allowed example", func(t *testing.T) {
		got := PrepStdin("-N1 -t 2", m)
		assert.Equal(t, "'-N1' '-t' '2'", got)
	})

	t.Run("warning msg", func(t *testing.T) {
		got := PrepStdin("--example \"test\"\"", m)
		assert.Empty(t, got)
	})
}

func Test_PrepRun(t *testing.T) {
	t.Run("run", func(t *testing.T) {
		assert.Equal(t, "bash -test script", PrepRun("script", []string{"bash", "-test"}))
	})

	t.Run("empty stdin", func(t *testing.T) {
		assert.Equal(t, "script", PrepRun("script", nil))
	})

	t.Run("empty slice", func(t *testing.T) {
		assert.Equal(t, "script", PrepRun("script", []string{}))
	})

	t.Run("string", func(t *testing.T) {
		assert.Equal(t, "example script", PrepRun("script", "example"))
	})
}

func TestUserDefArgs(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	t.Setenv(envkeys.UserEnvPrefix+"VALID_USER_ARGS", "-N1 --test=one")
	t.Setenv(envkeys.UserEnvPrefix+"INVALID_USER_ARGS", "-N1 --test=one'")

	msg := mock_logging.NewMockMessenger(ctrl)
	msg.EXPECT().Warn(gomock.Any(), "INVALID_USER_ARGS", gomock.Any())

	t.Run("disabled", func(t *testing.T) {
		assert.Empty(t, UserDefArgs("VALID_USER_ARGS", true, msg))
	})

	t.Run("valid", func(t *testing.T) {
		assert.Equal(t, "'-N1' '--test=one'", UserDefArgs("VALID_USER_ARGS", false, msg))
	})

	t.Run("invalid char", func(t *testing.T) {
		assert.Empty(t, UserDefArgs("INVALID_USER_ARGS", false, msg))
	})
}

func TestUserDefHostname(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	msg := mock_logging.NewMockMessenger(ctrl)
	msg.EXPECT().Warn(gomock.Any())

	t.Run("valid", func(t *testing.T) {
		t.Setenv(envkeys.UserEnvPrefix+envkeys.JacamarHostname, "test-host")
		assert.Equal(t, "'--bind=test-host'", UserDefHostname("--bind", msg))
	})

	t.Run("un-expanded", func(t *testing.T) {
		t.Setenv(envkeys.UserEnvPrefix+envkeys.JacamarHostname, "$HOSTNAME")
		assert.Equal(t, "--bind=\"$HOSTNAME\"", UserDefHostname("--bind", msg))
	})

	t.Run("invalid command", func(t *testing.T) {
		t.Setenv(envkeys.UserEnvPrefix+envkeys.JacamarHostname, "$(hostname)")
		assert.Empty(t, UserDefHostname("--bind", msg))
	})
}
