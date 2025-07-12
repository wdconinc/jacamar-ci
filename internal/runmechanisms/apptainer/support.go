package apptainer

import (
	"fmt"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
)

const (
	authUserEnv = "APPTAINER_DOCKER_USERNAME"
	authPassEnv = "APPTAINER_DOCKER_PASSWORD" // #nosec G101

	apptainerApp = "apptainer"
	bindOpt      = "--bind"
	hostnameOpt  = "--hostname"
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

	return run.PipeOutput(buildAppPull(gen, env, msg))
}

func userNotification(
	env envparser.ExecutorEnv,
	gen configure.General,
	msg logging.Messenger,
) {
	msg.Notify("Apptainer support (beta) enabled")
	msg.Stdout("Target Image: %s", env.ImageName)

	if gen.Apptainer.UserVolumeVariable != "" {
		msg.Stdout(
			"User volume mounting supported with %s* variables",
			gen.Apptainer.UserVolumeVariable,
		)
	}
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

// prepImageName ensures that an image defined in the user's CI yaml file
// can be used in the apptainer CLI.
func prepImageName(imageName string) string {
	if strings.Contains(imageName, "://") {
		return imageName
	}

	return "docker://" + imageName
}
