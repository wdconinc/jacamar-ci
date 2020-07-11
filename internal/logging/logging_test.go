package logging

import (
	"log/syslog"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_Messengers(t *testing.T) {
	msg := NewMessenger()

	t.Run("Testing printing functions", func(t *testing.T) {
		msg.Stdout("hello stdout")
		msg.Stderr("hello stderr")
		msg.Warn("hello %s", "warning")
		msg.Notify("hello notification")
		msg.Error("hello %s\n", "error")
	})
}

type loggerTests struct {
	logwriter *syslog.Writer
	c         context
	msg       string

	assertString func(*testing.T, string)
}

func Test_context_buildJSON(t *testing.T) {
	tests := map[string]loggerTests{
		"Basic log message provided": {
			c: context{
				ID:    "123",
				Short: "abc123",
				Name:  "example runner",
				Stage: "config_exec",
			},
			msg: "error message",
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, "{\"error message\":{\"jobid\":\"123\",\"runner-short\":\"abc123\",\"jacamar-name\":\"example runner\",\"ci-stage\":\"config_exec\",\"hostname\":\"\"}}", s)
			},
		},
		"Log message provided but not context specified": {
			c:   context{},
			msg: "error message",
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, "{\"error message\":{\"jobid\":\"\",\"runner-short\":\"\",\"jacamar-name\":\"\",\"ci-stage\":\"\",\"hostname\":\"\"}}", s)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := tt.c.buildJSON(tt.msg)

			if tt.assertString != nil {
				tt.assertString(t, got)
			}
		})
	}
}
