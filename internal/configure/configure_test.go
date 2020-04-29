package configure

import (
	"testing"

	"github.com/stretchr/testify/assert"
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
			assert.Equal(t, tt.wantErr, (err != nil))
		})
	}
}

func TestEncode(t *testing.T) {
	opt := Options{
		General: General{
			Name:     "Valid",
			Executor: "batch",
		},
		Batch: Batch{
			ArgumentsVariable: "SCHEDULER_PARAMETERS",
		},
	}
	t.Run("Encode valid options", func(t *testing.T) {
		_, err := Encode(opt)
		assert.Nil(t, err)
	})
}
