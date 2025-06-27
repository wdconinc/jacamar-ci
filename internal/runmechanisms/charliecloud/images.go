package charliecloud

import (
	"fmt"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms/utilities"
)

func pullImages(
	env envparser.ExecutorEnv,
	gen configure.General,
	msg logging.Messenger,
	run runmechanisms.Runner,
	stage glstages.Stage,
) error {
	if gen.Charliecloud.RunnerImage != "" {
		if err := execPull(
			env,
			gen,
			msg,
			run,
			gen.Charliecloud.RunnerImage,
			gen.Charliecloud.RunnerPullPolicy,
			true,
		); err != nil {
			return fmt.Errorf("unable to pull runner (%s): %w", gen.Charliecloud.RunnerImage, err)
		}
	}

	usrImage := userImage(gen, env, stage)
	if err := execPull(env, gen, msg, run, usrImage, env.PullPolicy, false); err != nil {
		return fmt.Errorf("unable to pull user image (%s): %w", usrImage, err)
	}

	return execConvert(gen, env, msg, run, usrImage, true)
}

func execPull(
	env envparser.ExecutorEnv,
	gen configure.General,
	msg logging.Messenger,
	run runmechanisms.Runner,
	image, policy string,
	runnerImg bool,
) error {
	if policy == "never" {
		return nil
	}

	if policy == "if-not-present" {
		_, err := run.ReturnOutput(buildChExists(env, gen, image))
		if err == nil {
			return nil
		}
	}

	stdin := buildChPull(env, gen, msg, image, runnerImg)

	return run.PipeOutput(stdin)
}

//

func execConvert(
	gen configure.General,
	env envparser.ExecutorEnv,
	msg logging.Messenger,
	run runmechanisms.Runner,
	image string,
	userImage bool,
) error {
	if convertDisabled(gen) {
		return nil
	}

	var sb strings.Builder
	sb.WriteString(utilities.ApplicationPath("ch-convert", gen.Charliecloud.ApplicationPath))
	sb.WriteString(fmt.Sprintf(" %s", image))
	sb.WriteString(fmt.Sprintf(" %s", squashName(env, userImage)))

	var stdin strings.Builder
	for _, v := range defaultEnv(env, gen) {
		stdin.WriteString(fmt.Sprintf("%s ", v))
	}
	stdin.WriteString(utilities.PrepStdin(sb.String(), msg))

	out, err := run.ReturnOutput(stdin.String())
	if err != nil {
		msg.Stderr(out)
		err = fmt.Errorf("unable to save image: %w", err)
	}

	return err
}

// convertDisabled identifies if based upon configuration if the image should
// be converted to SquashFS.
func convertDisabled(gen configure.General) bool {
	if gen.Charliecloud.DisableConvert {
		return true
	}

	if strings.TrimSpace(strings.ToLower(gen.Executor)) == "shell" {
		return true
	}

	return false
}

// getImage for the appropriate stage based upon configuration.
func getImage(env envparser.ExecutorEnv, gen configure.General, stage glstages.Stage) string {
	if stage.UserRunStage() {
		return userImage(gen, env, stage)
	}

	return gen.Charliecloud.RunnerImage
}

func userImage(gen configure.General, env envparser.ExecutorEnv, stage glstages.Stage) (img string) {
	if env.ImageName == "" {
		img = gen.Charliecloud.DefaultImage
	} else {
		img = env.ImageName
	}

	if stage.PrepareExecStage() || stage.PrepareScriptStage() {
		// During prepare stages we only use the default image name to be used
		// when pulling/saving the image.
		return
	} else if convertDisabled(gen) {
		return
	}

	return squashName(env, stage.UserRunStage())
}

func squashName(env envparser.ExecutorEnv, userImage bool) string {
	if userImage {
		return fmt.Sprintf("%s/image.sqfs", env.ScriptDir)
	}

	return fmt.Sprintf("%s/runner.sqfs", env.ScriptDir)
}
