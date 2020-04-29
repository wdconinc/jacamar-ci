package logger

import (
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
