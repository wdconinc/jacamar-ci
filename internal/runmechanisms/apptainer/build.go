package apptainer

import (
	"fmt"
	"os"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/augmenter"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms/utilities"
)

/*
	Functions that maintain the responsibly of constructing commands/stdin.
*/

func buildAppPull(
	gen configure.General,
	env envparser.ExecutorEnv,
	msg logging.Messenger,
) string {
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
	sb.WriteString(prepImageName(env.ImageName))

	var stdin strings.Builder
	for _, v := range authEnv {
		stdin.WriteString(fmt.Sprintf("%s ", v))
	}
	stdin.WriteString(utilities.PrepStdin(sb.String(), msg))

	return stdin.String()
}

func buildAppRun(
	gen configure.General,
	env envparser.ExecutorEnv,
	msg logging.Messenger,
	stage glstages.Stage,
) string {
	cmd := []string{
		utilities.ApplicationPath(apptainerApp, gen.Apptainer.ApplicationPath),
		"run",
		"--no-home",
		utilities.BuildsMount(bindOpt, true, env),
		utilities.CacheMount(bindOpt, true, env),
		utilities.ScriptMount(bindOpt, true, env),
		utilities.UserDefVolumes(gen.Apptainer.UserVolumeVariable, bindOpt, msg),
		utilities.UserDefHostname(hostnameOpt, msg),
	}

	if !gen.Apptainer.DisableUserArgs {
		proposedArgs := os.Getenv(envkeys.UserEnvPrefix + envkeys.ApptainerArgs)
		userArgs, err := augmenter.ConstructUserArgs(proposedArgs)
		if err != nil {
			msg.Warn(
				"Error encountered parsing %s value: %s",
				envkeys.ApptainerArgs,
				err.Error(),
			)
		} else {
			cmd = append(cmd, userArgs)
		}
	}

	cmd = append(cmd, sifName(env))

	cmdStr := strings.Join(cmd, " ")
	if stage.StepScriptStage() {
		msg.Stdout("Apptainer run command: %s", cmdStr)
	}

	return utilities.PrepStdin(cmdStr, msg)
}
