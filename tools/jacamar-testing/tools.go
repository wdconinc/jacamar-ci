// Package jacamartst maintains shared test functionality.
package jacamartst

import "os"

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
