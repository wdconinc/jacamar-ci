package charliecloud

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

func buildChExists(
	env envparser.ExecutorEnv,
	gen configure.General,
	image string,
) string {
	var stdin strings.Builder
	for _, v := range defaultEnv(env, gen) {
		stdin.WriteString(fmt.Sprintf("%s ", v))
	}

	stdin.WriteString(utilities.ApplicationPath("ch-image", gen.Charliecloud.ApplicationPath))
	stdin.WriteString(" list | grep ")
	stdin.WriteString(augmenter.MustConstructUserArgs(image))

	return stdin.String()
}

func buildChPull(
	env envparser.ExecutorEnv,
	gen configure.General,
	msg logging.Messenger,
	image string,
	runnerImg bool,
) string {
	authEnv, err := utilities.AuthVariables(env, image, authUserEnv, authPassEnv, runnerImg)
	if err != nil {
		msg.Warn("Unable to establish auth variables: %s", err.Error())
	}

	var sb strings.Builder
	sb.WriteString(utilities.ApplicationPath("ch-image", gen.Charliecloud.ApplicationPath))
	sb.WriteString(" pull ")
	if len(authEnv) > 0 {
		sb.WriteString("--auth ")
	}
	sb.WriteString(augmenter.MustConstructUserArgs(image))

	var stdin strings.Builder
	for _, v := range append(defaultEnv(env, gen), authEnv...) {
		stdin.WriteString(fmt.Sprintf("%s ", v))
	}
	stdin.WriteString(utilities.PrepStdin(sb.String(), msg))

	return stdin.String()
}

func buildChRun(
	gen configure.General,
	env envparser.ExecutorEnv,
	msg logging.Messenger,
	image string,
	stage glstages.Stage,
) string {
	cmd := []string{
		utilities.ApplicationPath("ch-run", gen.Charliecloud.ApplicationPath),
		"--write-fake",
		utilities.BuildsMount(bindOpt, false, env),
		utilities.CacheMount(bindOpt, false, env),
		utilities.ScriptMount(bindOpt, false, env),
		utilities.UserDefVolumes(gen.Charliecloud.UserVolumeVariable, bindOpt, msg),
	}

	if !gen.Charliecloud.DisableUserArgs {
		proposedArgs := os.Getenv(envkeys.UserEnvPrefix + envkeys.CharliecloudArgs)
		userArgs, err := augmenter.ConstructUserArgs(proposedArgs)
		if err != nil {
			msg.Warn(
				"Error encountered parsing %s value: %s",
				envkeys.CharliecloudArgs,
				err.Error(),
			)
		} else {
			cmd = append(cmd, userArgs)
		}
	}

	cmd = append(cmd, image)
	if stage.StepScriptStage() {
		msg.Stdout("Charliecloud run command: %s", strings.Join(cmd, " "))
	}
	cmd = append(cmd, "--")

	return utilities.PrepStdin(strings.Join(cmd, " "), msg)
}
