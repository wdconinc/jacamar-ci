package runmechanisms

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/logging"
)

const (
	maxFileOutput = 16384
)

// AllowedImage enforced rules relating to a potential default images coupled
// with an optional allowlist on the user proposed image.
func AllowedImage(
	imageName, defaultImage string,
	allowlist []string,
	msg logging.Messenger,
) error {
	if imageName == "" && defaultImage == "" {
		msg.Error("Please define an image for your CI job to continue.")
		return errors.New("missing user image with no default defined")
	}

	if len(allowlist) == 0 {
		return nil
	}

	var allowed bool
	for _, v := range allowlist {
		r, err := regexp.Compile(v)
		if err != nil {
			return err
		}

		if r.MatchString(imageName) {
			allowed = true
			break
		}
	}

	if !allowed {
		msg.Error("Image defined is not allowed due to runner configuration.")
		return errors.New("user defined image not allowed")
	}

	return nil
}

func FileOutput(filename, stdin string, cmdr command.Commander) (string, error) {
	_, err := cmdr.ReturnOutput(stdin + fmt.Sprintf("&> '%s'", filename))

	f, fileErr := os.Open(filepath.Clean(filename)) // #nosec G304
	if fileErr != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()

	var sb strings.Builder
	reader := bufio.NewReader(f)
	for {
		r, size, err := reader.ReadRune()
		if err != nil || size > maxFileOutput {
			break
		}
		sb.WriteRune(r)
	}

	return sb.String(), err
}

// RuntimePrep aim to support the execution of a container runtimes associated prep_script
// if provided.
func RuntimePrep(cmdr command.Commander, prepScript string) error {
	if prepScript != "" {
		out, err := cmdr.ReturnOutput(prepScript)
		if err != nil {
			return fmt.Errorf("failed to run PrepScript (%s): %s", prepScript, out)
		}
	}

	return nil
}
