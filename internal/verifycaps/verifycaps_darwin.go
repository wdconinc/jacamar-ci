// +build darwin

package verifycaps

import (
	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
)

// RestrictCapabilities checks auth binary for potentially unwanted capabilities and
// create a configuration context error and trigger a system failure to prevent potential
// issues until an administrator has made the necessary corrections.
func RestrictCapabilities(c arguments.ConcreteArgs, msg logging.Messenger, sysExit func()) {
	msg.Error("Capabilities only supported Linux.")
	sysExit()
}
