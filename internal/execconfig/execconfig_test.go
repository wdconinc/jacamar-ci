/*
	Add LICENSE details
*/

package execconfig

import (
	"testing"
)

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
