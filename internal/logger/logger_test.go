/*
	Add LICENSE details
*/

package logger

import (
	"fmt"
	"os"
	"testing"
)

func Test_Printers(t *testing.T) {
	t.Run("Testing printing functions", func(t *testing.T) {
		Standard("hello standard")
		Warn("hello %s", "warning")
		Notify("hello notification")
		Error("hello %s\n", "error")
	})
}

func Test_Loggers(t *testing.T) {
	os.Setenv(envPrefix, "123")
	defer os.Unsetenv(envPrefix)

	t.Run("Testing logging functions", func(t *testing.T) {
		LogDebug("hello debug")
		LogWarn("hello %v", fmt.Errorf("warning"))
		LogInfo("hello info")
		LogError("hello %s\n", "error")
	})
}
