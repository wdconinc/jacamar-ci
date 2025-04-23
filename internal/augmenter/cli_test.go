package augmenter

import (
	"strings"
	"testing"

	"github.com/google/shlex"
	"github.com/stretchr/testify/assert"
)

func makeIllegalStringLength() string {
	b := make([]string, maxLenCLI+1)
	for i := range b {
		b[i] = "a"
	}
	return strings.Join(b, "")
}

func Test_ConstructUserArgs(t *testing.T) {
	tests := map[string]rTests{
		"empty input": {
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"simple working example": {
			stage: "-N1 -t 2",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, "'-N1' '-t' '2'", s)
			},
		},
		"invalid quote": {
			stage: "--example test'",
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "EOF found when expecting closing quote")
			},
		},
		"remove quote": {
			stage: "--example \"test'\"",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"reverify quote": {
			stage: "--example \"test\"\"",
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "EOF found when expecting closing quote")
			},
		},
		"string size": {
			stage: makeIllegalStringLength(),
			assertError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "proposed CLI len surpasses maximum")
			},
		},
		"new line characters": {
			stage: "\nexample\nnewline\n",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, "'example' 'newline'", s)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := ConstructUserArgs(tt.stage)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertString != nil {
				tt.assertString(t, got)
			}
		})
	}
}

func Test_BuildArgWithValue(t *testing.T) {
	fullSplit, _ := shlex.Split(`--clusters=dev-one --clusters 'dev-two' -M dev-three -Mdev-four`)

	tests := map[string]struct {
		tar      string
		i        int
		split    []string
		expected string
	}{
		"avoid panic": {
			tar:      "--clusters",
			i:        1,
			split:    []string{"-N1", "--clusters"},
			expected: "",
		},
		"simple request": {
			tar:      "--clusters",
			i:        1,
			split:    []string{"-N1", "--clusters", "dev"},
			expected: "--clusters dev",
		},
		"caller error": {
			tar:      "--clusters",
			i:        10,
			split:    fullSplit,
			expected: "",
		},
		"--clusters=": {
			tar:      "--clusters",
			i:        0,
			split:    fullSplit,
			expected: "--clusters=dev-one",
		},
		"--clusters": {
			tar:      "--clusters",
			i:        1,
			split:    fullSplit,
			expected: "--clusters dev-two",
		},
		"-M": {
			tar:      "-M",
			i:        3,
			split:    fullSplit,
			expected: "-M dev-three",
		},
		"-Mstr": {
			tar:      "-M",
			i:        5,
			split:    fullSplit,
			expected: "-Mdev-four",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := BuildArgWithValue(tt.tar, tt.i, tt.split)
			assert.Equal(t, tt.expected, got)
		})
	}
}
