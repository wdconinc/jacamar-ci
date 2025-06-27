package podman

import (
	"fmt"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
)

const (
	authFileKey = "REGISTRY_AUTH_FILE"

	podmanApp     = "podman"
	authOpt       = "--authfile"
	entrypointOpt = "--entrypoint"
	hostnameOpt   = "--hostname"
	rmOpt         = "--rm"
	volumeOpt     = "--volume"
	terminalOpt   = "--tty"
)

// getImage for the appropriate stage based upon configuration.
func getImage(env envparser.ExecutorEnv, gen configure.General, stage glstages.Stage) string {
	if stage.UserRunStage() {
		return userImage(gen, env, stage)
	}

	return gen.Podman.RunnerImage
}

// pullImages implements the required 'podman pull' for both user and runner images adhering
// to configuration requirements. Baring any errors users should only see the output from
// their job image being retrieved.
func pullImages(
	env envparser.ExecutorEnv,
	gen configure.General,
	msg logging.Messenger,
	run runmechanisms.Runner,
	stage glstages.Stage,
) error {
	if gen.Podman.RunnerImage != "" {
		out, err := execPull(
			gen,
			env,
			run,
			gen.Podman.RunnerImage,
			gen.Podman.RunnerPullPolicy,
			stage,
			false,
		)
		if err != nil {
			msg.Stderr(out)
			return fmt.Errorf("unable to pull runner image (%s): %w", gen.Podman.RunnerImage, err)
		}
	}

	usrImage := userImage(gen, env, stage)
	out, err := execPull(gen, env, run, usrImage, env.PullPolicy, stage, true)
	msg.Stdout(out)
	if err != nil {
		return fmt.Errorf("unable to pull user image (%s): %w", usrImage, err)
	}

	return execSave(gen, env, msg, run, usrImage)
}

func execPull(
	gen configure.General,
	env envparser.ExecutorEnv,
	run runmechanisms.Runner,
	image, policy string,
	stage glstages.Stage,
	usrImage bool,
) (string, error) {
	// We need to translate the GitLab runner defined policies
	// to those Podman will observe when required.
	// https://docs.gitlab.com/ee/ci/yaml/#imagepull_policy
	// https://docs.podman.io/en/latest/markdown/podman-run.1.html#pull-policy
	if policy == "never" {
		return "", nil
	}

	if policy == "if-not-present" {
		_, err := run.ReturnOutput(buildPodmanExists(gen, image))
		if err == nil {
			return "", nil
		}
	}

	// Treat "always" as the default policy.
	return run.ReturnOutput(buildPodmanPull(gen, env, image, stage, usrImage))
}

func userImage(gen configure.General, env envparser.ExecutorEnv, stage glstages.Stage) (img string) {
	if env.ImageName == "" {
		img = gen.Podman.DefaultImage
	} else {
		img = env.ImageName
	}

	if archiveDisabled(gen) {
		return
	} else if stage.PrepareExecStage() || stage.PrepareScriptStage() {
		// During prepare stages we only use the default image name to be used
		// when pulling/saving the image.
		return
	}

	return archiveImage(gen, env)
}

func userNotification(
	env envparser.ExecutorEnv,
	gen configure.General,
	msg logging.Messenger,
	stage glstages.Stage,
) {
	msg.Notify("Podman support enabled")
	msg.Stdout("Target Image: %s", userImage(gen, env, stage))
	if gen.Podman.RunnerImage != "" {
		msg.Stdout("Runner Image: %s", gen.Podman.RunnerImage)
	}

	if gen.Podman.StepScriptOnly {
		msg.Stdout("Utilization limited to step_script/build_script only")
	}
	if gen.Podman.UserVolumeVariable != "" {
		msg.Stdout(
			"User volume mounting supported with %s* variables",
			gen.Podman.UserVolumeVariable,
		)
	}
}

func identifyEntrypoint(cfg []string) string {
	if len(cfg) == 0 {
		return ""
	}

	var sb strings.Builder
	if len(cfg) == 1 {
		sb.WriteString(cfg[0])
	} else {
		sb.WriteString(fmt.Sprintf("[\"%s\"", cfg[0]))
		for _, v := range cfg[1:] {
			sb.WriteString(fmt.Sprintf(",\"%s\"", v))
		}
		sb.WriteString("]")
	}

	return fmt.Sprintf(" %s '%s'", entrypointOpt, sb.String())
}

func rmContainerOpt(gen configure.General) string {
	if gen.Podman.DisableContainerRemoval {
		return ""
	}

	return rmOpt
}
