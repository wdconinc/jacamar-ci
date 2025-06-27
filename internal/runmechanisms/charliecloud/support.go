package charliecloud

import (
	"fmt"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
)

const (
	authUserEnv = "CH_IMAGE_USERNAME"
	authPassEnv = "CH_IMAGE_PASSWORD"
	imgStoreEnv = "CH_IMAGE_STORAGE"

	bindOpt = "--bind"
)

func defaultEnv(env envparser.ExecutorEnv, gen configure.General) (s []string) {
	if gen.Charliecloud.ImageStorageDir != "" {
		s = append(s, fmt.Sprintf(
			"%s=%s/%s.ch",
			imgStoreEnv,
			strings.TrimRight(gen.Charliecloud.ImageStorageDir, "/"),
			env.Username,
		))
	}

	return
}

func userNotification(
	env envparser.ExecutorEnv,
	gen configure.General,
	msg logging.Messenger,
	stage glstages.Stage,
) {
	msg.Notify("Charliecloud support enabled")
	msg.Stdout("Target Image: %s", userImage(gen, env, stage))
	if gen.Charliecloud.RunnerImage != "" {
		msg.Stdout("Runner Image: %s", gen.Charliecloud.RunnerImage)
	}

	if gen.Charliecloud.StepScriptOnly {
		msg.Stdout("Utilization limited to step_script/build_script only")
	}
	if gen.Charliecloud.UserVolumeVariable != "" {
		msg.Stdout(
			"User volume mounting supported with %s* variables",
			gen.Charliecloud.UserVolumeVariable,
		)
	}
}
