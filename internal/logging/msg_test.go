package logging

import "testing"

func Test_Messengers(t *testing.T) {
	msg := NewMessenger()

	// We currently aren't testing the output, just verify there are
	// no unexpected panics or visually confirm during development.
	t.Run("Testing printing functions", func(t *testing.T) {
		msg.Stdout("hello stdout")
		msg.Stderr("hello stderr")
		msg.Stderr("hello %s", "world")
		msg.Warn("hello %s", "warning")
		msg.Notify("hello notification")
		msg.Error("hello %s\n", "error")
	})
}
