// Package jacamartst maintains shared test functionality.
package jacamartst

import (
	"io/ioutil"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

// SetEnv sets the OS environment variables.
func SetEnv(m map[string]string) {
	for key, value := range m {
		os.Setenv(key, value)
	}
}

// UnsetEnv removes the OS environment variabels.
func UnsetEnv(m map[string]string) {
	for key := range m {
		os.Unsetenv(key)
	}
}

// WriteTmpFile creates a temporary file with the provided prefix
// and the contents. Full file path returned if successful.
func WriteTmpFile(t *testing.T, prefix, contents string) string {
	file, err := ioutil.TempFile(os.TempDir(), prefix)
	assert.NoError(t, err, "error creation TempFile")
	defer file.Close()

	text := []byte(contents)
	_, err = file.Write(text)
	assert.NoError(t, err, "error writing contents")

	return file.Name()
}
