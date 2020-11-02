package logging

import (
	"testing"
)

func Test_Messengers(t *testing.T) {
	msg := NewMessenger()

	t.Run("Testing printing functions", func(t *testing.T) {
		msg.Stdout("hello stdout")
		msg.Stderr("hello stderr")
		msg.Stderr("hello %s", "world")
		msg.Warn("hello %s", "warning")
		msg.Notify("hello notification")
		msg.Error("hello %s\n", "error")
	})
}
