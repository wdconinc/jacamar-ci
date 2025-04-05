package apptainer

import (
	"fmt"
	"os"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/augmenter"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/configure"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/logging"
)

const (
	apptainerApp = "apptainer"
	bindOpt      = "--bind"
)

func buildAppRun(
	gen configure.General,
	env envparser.ExecutorEnv,
	msg logging.Messenger,
	stage string,
) string {
	var sb strings.Builder

	sb.WriteString(runmechanisms.ApplicationPath(apptainerApp, gen.Apptainer.ApplicationPath))
	sb.WriteString(" run --no-home ")
	sb.WriteString(buildsMountOpt(env))
	sb.WriteString(cacheMountOpt(env))
	sb.WriteString(scriptMountOpt(env))
	sb.WriteString(userDefVolumes(gen, msg))

	if !gen.Apptainer.DisableUserArgs {
		proposedArgs := os.Getenv(envkeys.UserEnvPrefix + envkeys.JacamarApptainerArgs)
		userArgs, err := augmenter.ConstructUserArgs(proposedArgs)
		if err != nil {
			msg.Warn(
				"Error encountered parsing %s value: %s",
				envkeys.JacamarApptainerArgs,
				err.Error(),
			)
		} else {
			sb.WriteString(userArgs)
		}
	}

	sb.WriteString(" ")
	sb.WriteString(sifName(env))

	if glstages.StepScriptStage(stage) {
		msg.Stdout("Apptainer run command: %s", sb.String())
	}

	return runmechanisms.PrepStdin(sb.String(), msg)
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

func userDefVolumes(gen configure.General, msg logging.Messenger) string {
	vols, err := envparser.ContainerVolumes(gen.Apptainer.UserVolumeVariable)
	if err != nil {
		msg.Warn(err.Error())
	}

	var sb strings.Builder
	for _, v := range vols {
		sb.WriteString(fmt.Sprintf(" %s %s", bindOpt, v))
	}

	return sb.String()
}

func buildsMountOpt(env envparser.ExecutorEnv) string {
	return fmt.Sprintf(" %s %s", bindOpt, env.BuildsDir)
}

func cacheMountOpt(env envparser.ExecutorEnv) string {
	return fmt.Sprintf(" %s %s", bindOpt, env.CacheDir+"/"+env.ProjectPath)
}

func scriptMountOpt(env envparser.ExecutorEnv) string {
	return fmt.Sprintf(" %s %s", bindOpt, env.ScriptDir)
}
