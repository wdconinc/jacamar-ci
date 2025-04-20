// Package utilities aims to organize shared functionality that exists between the potential
// run_mechanisms into a centralized and tested package.
package utilities

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/augmenter"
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

func ApplicationPath(tarApp, overridePath string) string {
	if overridePath != "" {
		path := filepath.Clean(strings.TrimSpace(overridePath))
		f, _ := os.Stat(path)
		// We may not be able to verify the file path exists. It is trusted
		// that when that occurs the admin configuration is accurate.
		if f != nil && f.IsDir() {
			if !strings.HasSuffix(overridePath, "/") {
				path += "/"
			}
			path += tarApp
		}

		return path
	}

	path, err := exec.LookPath(tarApp)
	if err == nil {
		path, err = filepath.Abs(path)
		if err == nil {
			return path
		}
	}

	// Fallback to a default location if all else fails.
	return "/usr/bin/" + tarApp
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

func PrepRun(script string, stdin any) string {
	var sb strings.Builder

	switch stdin := stdin.(type) {
	case string:
		sb.WriteString(stdin)
	case []string:
		sb.WriteString(strings.Join(stdin, " "))
	}

	if sb.Len() > 0 {
		sb.WriteString(" ")
	}

	sb.WriteString(script)

	return sb.String()
}

// PrepStdin constructs potential user provided arguments into a single standard-in
// that can be passed to a shell/command. Error are logged but will only result in an
// empty string.
func PrepStdin(stdin string, msg logging.Messenger) string {
	s, err := augmenter.ConstructUserArgs(stdin)
	if err != nil {
		msg.Warn(
			"Internal error encountered constructing command input: %s",
			err.Error(),
		)

		return ""
	}

	return s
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
