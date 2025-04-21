package apptainer

import (
	"fmt"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms/utilities"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/configure"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/logging"
)

const (
	authUserEnv = "APPTAINER_DOCKER_USERNAME"
	authPassEnv = "APPTAINER_DOCKER_PASSWORD" // #nosec G101
)

func pullImages(
	env envparser.ExecutorEnv,
	gen configure.General,
	msg logging.Messenger,
	run runmechanisms.Runner,
) error {
	if env.PullPolicy == "never" {
		return nil
	}

	// Ideally we could shift to relying on --authfile in the future; however,
	// in some cases I've noticed older versions that don't appear to have this
	// option or the registry sub-command.
	authEnv, err := utilities.AuthVariables(
		env,
		stripURI(env.ImageName),
		authUserEnv,
		authPassEnv,
		false,
	)
	if err != nil {
		msg.Warn("Unable to establish auth variables: %s", err.Error())
	}
	var sb strings.Builder

	sb.WriteString(utilities.ApplicationPath(apptainerApp, gen.Apptainer.ApplicationPath))
	sb.WriteString(" pull ")

	if env.PullPolicy == "always" {
		sb.WriteString("-F ")
	}

	sb.WriteString(sifName(env))
	sb.WriteString(" ")
	sb.WriteString(env.ImageName)

	var stdin strings.Builder
	for _, v := range authEnv {
		stdin.WriteString(fmt.Sprintf("%s ", v))
	}
	stdin.WriteString(utilities.PrepStdin(sb.String(), msg))

	return run.PipeOutput(stdin.String())
}

func sifName(env envparser.ExecutorEnv) string {
	return fmt.Sprintf("%s/image.sif", env.ScriptDir)
}

func stripURI(imageName string) string {
	s := strings.Index(imageName, "://")
	if s > 0 {
		return imageName[s+3:]
	}

	return imageName
}
