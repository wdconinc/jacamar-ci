package podman

/*
	Functions that maintain the responsibly of constructing commands/stdin.
*/

import (
	"fmt"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/augmenter"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms/utilities"
)

func buildPodmanExists(gen configure.General, image string) string {
	cmd := []string{
		utilities.ApplicationPath(podmanApp, gen.Podman.ApplicationPath),
		"image",
		"exists",
		augmenter.MustConstructUserArgs(image),
	}

	return strings.Join(cmd, " ")
}

func buildPodmanPull(
	gen configure.General,
	env envparser.ExecutorEnv,
	image string,
	stage glstages.Stage,
	usrImage bool,
) string {
	authOpts := authFileOpt(env, stage, usrImage)

	cmd := []string{
		utilities.ApplicationPath(podmanApp, gen.Podman.ApplicationPath),
		"pull",
		augmenter.MustConstructUserArgs(authOpts),
	}

	if len(gen.Podman.PullOptions) > 0 {
		cmd = append(cmd, augmenter.MustConstructUserArgs(strings.Join(gen.Podman.PullOptions, " ")))
	}

	cmd = append(cmd, augmenter.MustConstructUserArgs(image))

	return strings.Join(cmd, " ")
}

func buildPodmanSave(
	gen configure.General,
	env envparser.ExecutorEnv,
	image string,
) string {
	cmd := []string{
		utilities.ApplicationPath(podmanApp, gen.Podman.ApplicationPath),
		"save",
		"--quiet",
		augmenter.MustConstructUserArgs(fmt.Sprintf("--output=%s", archivePath(env))),
		augmenter.MustConstructUserArgs(fmt.Sprintf("--format=%s", archiveFormat(gen))),
		augmenter.MustConstructUserArgs(image),
	}

	return strings.Join(cmd, " ")
}

func buildPodmanRun(
	gen configure.General,
	env envparser.ExecutorEnv,
	msg logging.Messenger,
	image string,
	stage glstages.Stage,
) string {
	authOpts := authFileOpt(env, stage, stage.UserRunStage())
	options := buildOptions(gen, env, stage)

	cmd := []string{
		utilities.ApplicationPath(podmanApp, gen.Podman.ApplicationPath),
		"run",
		utilities.BuildsMount(volumeOpt, true, env),
		utilities.CacheMount(volumeOpt, true, env),
		utilities.ScriptMount(volumeOpt, true, env),
		utilities.UserDefVolumes(gen.Podman.UserVolumeVariable, volumeOpt, msg),
		utilities.UserDefHostname(hostnameOpt, msg),
		augmenter.MustConstructUserArgs(authOpts),
		augmenter.MustConstructUserArgs(options),
		// The process to pull the image has already occurred and should be locally available.
		"--pull=never",
		rmContainerOpt(gen),
		utilities.UserDefArgs(envkeys.PodmanArgs, gen.Podman.DisableUserArgs, msg),
		terminalOpt,
		augmenter.MustConstructUserArgs(image),
	}

	cmdStr := strings.Join(cmd, " ")
	if stage.StepScriptStage() {
		msg.Stdout("Podman run command: %s", cmdStr)
	}

	return cmdStr
}

func buildOptions(
	gen configure.General,
	env envparser.ExecutorEnv,
	stage glstages.Stage,
) (options string) {
	var sharedOptions string

	if stage.UserRunStage() {
		options = strings.Join(gen.Podman.CustomOptions, " ")
		if len(gen.Podman.CustomEntryPoint) > 0 {
			sharedOptions = identifyEntrypoint(gen.Podman.CustomEntryPoint)
		} else if env.ImageEntryPoint != "" {
			sharedOptions = identifyEntrypoint(strings.Split(env.ImageEntryPoint, ","))
		}
	} else {
		options = strings.Join(gen.Podman.RunnerOptions, " ")
		sharedOptions = identifyEntrypoint(gen.Podman.RunnerEntryPoint)
	}

	options += sharedOptions

	return
}
