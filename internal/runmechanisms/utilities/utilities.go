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
	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/usertools"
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

// CreateRunScript generates a shell script that can be used to easily launch the generated
// container run command and GitLab job script. This offers better support for job submission
// via any of the supported schedulers.
func CreateRunScript(shell, runCmd, script, scriptDir string, stage glstages.Stage, tarEnv []string) string {
	var sb strings.Builder

	sb.WriteString("#!" + shell + "\n")
	for _, v := range tarEnv {
		sb.WriteString(fmt.Sprintf("export %s\n", v))
	}
	sb.WriteString(runCmd)
	sb.WriteString(" ")
	sb.WriteString(script)

	filename := fmt.Sprintf("%s/%v-container.bash", scriptDir, stage)

	_ = usertools.CreateScript(filename, sb.String())

	return filename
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

// UserDefArgs constructions CLI arguments that can optionally be declared by a user,
// failure to parse for shell escapes will result in a warning message and an empty
// return value.
func UserDefArgs(envKey string, cfgDisable bool, msg logging.Messenger) string {
	if cfgDisable {
		return ""
	}

	proposedArgs := os.Getenv(envkeys.UserEnvPrefix + envKey)
	userArgs, err := augmenter.ConstructUserArgs(proposedArgs)
	if err != nil {
		msg.Warn("Error encountered parsing %s value: %s", envKey, err.Error())
		return ""
	}

	return userArgs
}

// UserDefHostname constructs a --hostname="$HOSTNAME" argument.
func UserDefHostname(hostnameOpts string, msg logging.Messenger) (s string) {
	val, found, err := envparser.ContainerHostname()
	if err != nil {
		// We need to notify the user of this scenario so they can make corrections to the variable.
		msg.Warn(err.Error())
	} else if found {
		// The ContainerHostname function has already verified the value and we need to support cases
		// where specific values will have variables that need expanded in the Bash script. There
		// remains a need ot find a cleaner solution in the future.
		if strings.Contains(val, "$") {
			s = fmt.Sprintf("%s=\"%s\"", hostnameOpts, val)
		} else {
			s = augmenter.MustConstructUserArgs(
				fmt.Sprintf("%s=%s", hostnameOpts, val),
			)
		}
	}

	return
}
