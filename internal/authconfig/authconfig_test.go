/*
	Add LICENSE details
*/

package authconfig

import (
	"os"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/hpc-executor/internal/execconfig"
)

// Realization of ../../test/testdata/valid_full_config.toml as Options struct
var fullOptions Options

func TestNew_FullCfg(t *testing.T) {
	validCfg := "../../test/testdata/valid_full_config.toml"
	if err := os.Chmod(validCfg, 0600); err != nil {
		t.Errorf("error during test prepartion: %w", err)
	}
	t.Run("Load complete config", func(t *testing.T) {
		contents, err := LoadFile("../../test/testdata/valid_full_config.toml")
		if err != nil {
			t.Errorf("LoadFile() error = %v, wantErr %v", err, false)
			return
		}
		if !reflect.DeepEqual(contents, fullOptions) {
			t.Errorf("LoadContents() = %v, want %v", contents, fullOptions)
		}
	})
}

func TestLoadFile(t *testing.T) {
	permFile := "/var/tmp/permissions.toml"
	file, _ := os.Create(permFile)
	if err := os.Chmod(permFile, 0606); err != nil {
		t.Errorf("error during test prepartion: %w", err)
	}
	file.Close()
	defer os.Remove(permFile)

	validCfg := "../../test/testdata/valid_marshel_config.toml"
	if err := os.Chmod(validCfg, 0600); err != nil {
		t.Errorf("error during test prepartion: %w", err)
	}

	type args struct {
		file string
	}
	tests := []struct {
		name    string
		args    args
		want    Options
		wantErr bool
	}{
		{
			name:    "No file",
			args:    args{file: "/not/a/file.toml"},
			want:    Options{},
			wantErr: true,
		}, {
			name:    "Invalid permissions",
			args:    args{file: permFile},
			want:    Options{},
			wantErr: true,
		}, {
			name: "Valid configuration",
			args: args{file: validCfg},
			want: Options{
				General: execconfig.General{
					Name:     "Valid",
					Executor: "batch",
				},
				Batch: execconfig.Batch{
					ArgumentsVariable: "SCHEDULER_PARAMETERS",
				},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := LoadFile(tt.args.file)
			if (err != nil) != tt.wantErr {
				t.Errorf("LoadFile() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("LoadFile() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLoadContents(t *testing.T) {
	type args struct {
		contents string
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name:    "No contents",
			args:    args{contents: ""},
			wantErr: true,
		}, {
			name: "Invalid TOML",
			args: args{
				contents: `[general]
name = "Invalid"
executor = 42
`,
			},
			wantErr: true,
		}, {
			name: "Valid configuration",
			args: args{
				contents: `[general]
name = "Valid"
executor = "batch"

[batch]
arguments_variable = "SCHEDULER_PARAMETERS"
`,
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := LoadContents(tt.args.contents)
			if (err != nil) != tt.wantErr {
				t.Errorf("LoadContents() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

func init() {
	fullOptions = Options{
		General: execconfig.General{
			Name:         "Complete config",
			Executor:     "Batch",
			RunMechanism: "setuid",
			RetainLogs:   true,
		},
		Auth: Auth{
			Enabled:        true,
			DataDir:        "/ecp",
			UserWhitelist:  []string{"u1"},
			UserBlacklist:  []string{"g1", "g2"},
			GroupWhitelist: []string{"u2"},
			GroupBlacklist: []string{"g3"},
			ShellWhitelist: []string{"/bin/bash"},
			RunAs: RunAs{
				Enabled:          true,
				ValidationScript: "valid.bash",
				RunAsVariable:    "RUNAS",
			},
		},
		Batch: execconfig.Batch{
			ArgumentsVariable: "SCHEDULER_PARAMETERS",
			AccountingLogs:    "/logs",
			CommandDelay:      "30s",
			NFSTimeout:        "1m",
		},
	}
}

func TestOptions_GenerateExecContents(t *testing.T) {
	assert := assert.New(t)

	_, err := fullOptions.GenerateExecContents()
	assert.Nil(err, "Successful ExecConfig generation()")
}
