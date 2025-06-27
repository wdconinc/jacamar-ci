package podman

import (
	"errors"
	"fmt"

	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms/basic"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms/utilities"
)

type internal struct {
	// stage currently of the custom executor.
	stage glstages.Stage
	// shell that should be used to running scripts.
	shell string
	// scriptDir fully qualified directory where all job scripts should be stored.
	scriptDir string
	// podmanRun prepared 'podman run' command (without [COMMAND [ARG...]])
	podmanRun string
}

type mechanism struct {
	internal
	basic.Mechanism
}

// PrepSetup provides basic validation for both the Jacamar CI configuration and user provided
// variables for the Podman mechanism. It should be run during prepare_exec stage in order to
// ensure that once utilized in a downscoped environments known errors are avoided. Users will
// be provided errors messages where appropriate.
func PrepSetup(
	env envparser.ExecutorEnv,
	gen configure.General,
	msg logging.Messenger,
	run runmechanisms.Runner,
) error {
	if gen.Podman.RunnerImage == "" && gen.ForceMechanism {
		// We do not currently support a default runner registry/version.
		return errors.New("missing Podman runner_image configuration")
	}

	if err := utilities.AllowedImage(
		env.ImageName,
		gen.Podman.DefaultImage,
		gen.Podman.ImageAllowlist,
		msg,
	); err != nil {
		return err
	}

	if err := generateAuthFile(env); err != nil {
		return fmt.Errorf("failed to generate auth file: %w", err)
	}

	return pullImages(env, gen, msg, run, glstages.PrepareScript)
}

// NewMechanism generates an implementation of the Runner interface supporting the
// goal of launching all GitLab generated job scripts via the container runtime locally
// within the user's namespace.
func NewMechanism(
	cmdr command.Commander,
	env envparser.ExecutorEnv,
	gen configure.General,
	msg logging.Messenger,
	stage glstages.Stage,
) (runmechanisms.Runner, error) {
	if stage.PrepareExecStage() {
		if err := utilities.RuntimePrep(cmdr, gen.Podman.PrepScript); err != nil {
			return nil, err
		}

		userNotification(env, gen, msg, stage)

		// We cannot pull/use images at this point in the stage as we rely upon the creation
		// of several standard directories to mount into the container. These are only
		// present after 'jacamar' has created them, after this point the 'PrepSetup' function
		// should be called to finalize setup.
		return basic.NewMechanism(cmdr), nil
	} else if stage.CleanupExecStage() {
		// Cleanup does not invoke runner generated scripts. Additionally, we cannot
		// rely upon a functional container in case of failures.
		return basic.NewMechanism(cmdr), nil
	}

	if !stage.UserRunStage() && gen.Podman.RunnerImage == "" && !gen.ForceMechanism {
		return basic.NewMechanism(cmdr), nil
	}

	if !stage.StepScriptStage() && gen.Podman.StepScriptOnly {
		return basic.NewMechanism(cmdr), nil
	}

	image := getImage(env, gen, stage)
	runCmd := buildPodmanRun(gen, env, msg, image, stage)

	return mechanism{
		internal{
			stage:     stage,
			shell:     command.IdentifyShell(gen),
			scriptDir: env.ScriptDir,
			podmanRun: runCmd,
		},
		basic.NewMechanism(cmdr),
	}, nil
}

func (m mechanism) JobScriptOutput(script string, stdin any) error {
	return m.JobSuffixScriptOutput(script, "", stdin)
}

func (m mechanism) JobSuffixScriptOutput(script, suffix string, stdin any) error {
	if m.SigtermReceived() {
		// SIGTERM captured, don't launch new job scripts.
		return nil
	}

	podmanScript := utilities.CreateRunScript(m.shell, m.podmanRun, script, m.scriptDir, m.stage, []string{})

	return m.PipeOutput(utilities.PrepRun(podmanScript, stdin) + suffix)
}

func (m mechanism) JobScriptReturn(script string, stdin any) (string, error) {
	if m.SigtermReceived() {
		// SIGTERM captured, don't launch new job scripts.
		return "", nil
	}

	podmanScript := utilities.CreateRunScript(m.shell, m.podmanRun, script, m.scriptDir, m.stage, []string{})

	return m.ReturnOutput(utilities.PrepRun(podmanScript, stdin))
}
