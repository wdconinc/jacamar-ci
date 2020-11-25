package auth

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/cmd/preparations"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
)

// jacamarCmd builds a valid stdin to invoke Jacamar via a defined run mechanism.
func jacamarCmd(auth configure.Auth, stage string) string {
	var b bytes.Buffer

	if auth.SourceScript != "" {
		b.WriteString(fmt.Sprintf("source %s && ", filepath.Clean(auth.SourceScript)))
	}
	b.WriteString("exec ")

	if auth.JacamarPath != "" {
		b.WriteString(filepath.Clean(strings.TrimSpace(auth.JacamarPath)))
		if !strings.HasSuffix(b.String(), "jacamar") {
			if !strings.HasSuffix(auth.JacamarPath, "/") {
				b.WriteString("/")
			}
			b.WriteString("jacamar")
		}
	} else {
		b.WriteString("jacamar")
	}

	b.WriteString(" " + stage)
	return b.String()
}

// Error message generated in Jacamar-Auth can be attributed to potentially sensitive
// processes carried out by a privileged user. As such all error messages should be
// minimized when they are potentially conveyed directly to the user's job log.

func jobCtxError(c arguments.ConcreteArgs, msg logging.Messenger, err error) {
	if c.Cleanup == nil {
		preparations.StdError(
			c,
			"unable to identify job context, please verify configuration/deployment",
			msg,
			sysExit,
		)
		return
	}
	preparations.StdError(
		c,
		fmt.Sprintf("error during JobContext() process, %s", err.Error()),
		msg,
		cleanupExit,
	)
}

func authError(c arguments.ConcreteArgs, msg logging.Messenger, err error) {
	if c.Cleanup == nil {
		preparations.StdError(
			c,
			"you are current unauthorized to use this runner",
			msg,
			sysExit,
		)
		return
	}
	preparations.StdError(
		c,
		fmt.Sprintf("error during NewValidUser() process, %s", err.Error()),
		msg,
		cleanupExit,
	)
}

func runMechError(c arguments.ConcreteArgs, msg logging.Messenger, err error) {
	if c.Cleanup == nil {
		preparations.StdError(
			c,
			"error encountered while attempting to initialize runner mechanism",
			msg,
			sysExit,
		)
		return
	}
	preparations.StdError(
		c,
		fmt.Sprintf("error during runMechanism() creation %s", err.Error()),
		msg,
		cleanupExit,
	)
}

func brokerError(c arguments.ConcreteArgs, msg logging.Messenger, err error) {
	if c.Cleanup == nil {
		preparations.StdError(
			c,
			"error encountered while configuring support for broker service",
			msg,
			cleanupExit,
		)
		return
	}
	preparations.StdError(
		c,
		fmt.Sprintf("error during broker service configuration, %s", err.Error()),
		msg,
		cleanupExit,
	)
}
