// Package verifycaps manages interactions with the underlying system
// to verify and enforce supported usage of Linux capabilities(7).
package verifycaps

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"kernel.org/pub/linux/libs/security/libcap/cap"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/errorhandling"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
)

// CurrentExec checks the executable for unsupported Unix permissions and
// capabilities. These include allowing public/group access when any capability
// is detected and allowing known capability requirements to be inheritable.
// If encountered a configuration error and system failure will be triggered.
func CurrentExec(c arguments.ConcreteArgs, msg logging.Messenger, sysExit func()) {
	// There are no pointers in this workflow, and in the rare case of a failure an empty string
	// will be used as an argument.
	path, _ := os.Executable()
	path, _ = filepath.EvalSymlinks(path)

	if err := checkFile(path); err != nil {
		// Error must be obfuscated in case the verification not preformed before opening
		// access to all users.
		errorhandling.MessageError(c, msg, errorhandling.NewJobCtxError(err))
		sysExit()
	}
}

func checkFile(path string) (err error) {
	file, err := os.Stat(path)
	if path == "" || err != nil {
		return errors.New("unable to evaluate path for Jacamar-Auth executable")
	}

	caps, err := cap.GetFile(path)
	if err != nil || caps == nil {
		// Indicates a lack of capabilities since we've already ensured the file exists.
		return nil
	}

	setuidIn, setuidErr := caps.GetFlag(cap.Inheritable, cap.SETUID)
	setgidIn, setgidErr := caps.GetFlag(cap.Inheritable, cap.SETGID)

	if !(file.Mode() == os.FileMode(0700)) && !(file.Mode() == os.FileMode(0500)) {
		err = fmt.Errorf(
			"binary capabilities detected, %s",
			"ensure all group/world file permissions removed from Jacamar-Auth",
		)
	} else if (setuidIn || setuidErr != nil) || (setgidIn || setgidErr != nil) {
		err = fmt.Errorf(
			"capabilities inheritable (%s), only effective/permitted",
			caps.String(),
		)
	}

	return err
}
