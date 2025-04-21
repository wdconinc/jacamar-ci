package apptainer

import (
	"errors"
	"fmt"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms/basic"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms/utilities"
	"gitlab.com/ecp-ci/jacamar-ci/internal/usertools"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/configure"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/logging"
)

type internal struct {
	cmdr command.Commander
	// stage currently of the custom executor.
	stage string
	// shell that should be used to running scripts.
	shell string
	// scriptDir fully qualified directory where all job scripts should be stored.
	scriptDir string
	appRun    string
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
	if gen.ForceMechanism {
		return errors.New("force_mechanism not supported for Apptainer")
	}

	if err := utilities.AllowedImage(
		env.ImageName,
		"", // No default image support.
		gen.Apptainer.ImageAllowlist,
		msg,
	); err != nil {
		return err
	}

	return pullImages(env, gen, msg, run)
}

// NewMechanism generates an implementation of the Runner interface supporting the
// goal of launching all GitLab generated job scripts via the container runtime locally
// within the user's namespace.
func NewMechanism(
	cmdr command.Commander,
	env envparser.ExecutorEnv,
	gen configure.General,
	msg logging.Messenger,
	stage string,
) (runmechanisms.Runner, error) {
	if glstages.PrepareExecStage(stage) {
		if err := utilities.RuntimePrep(cmdr, gen.Apptainer.PrepScript); err != nil {
			return nil, err
		}

		userNotification(env, gen, msg)

		// We cannot pull/use images at this point in the stage as we rely upon the creation
		// of several standard directories to mount into the container. These are only
		// present after 'jacamar' has created them, after this point the 'PrepSetup' function
		// should be called to finalize setup.
		return basic.NewMechanism(cmdr), nil
	} else if glstages.CleanupExecStage(stage) {
		// Cleanup does not invoke runner generated scripts. Additionally, we cannot
		// rely upon a functional container in case of failures.
		return basic.NewMechanism(cmdr), nil
	} else if !glstages.UserRunStage(stage) {
		return basic.NewMechanism(cmdr), nil
	}

	mech := mechanism{
		internal{
			cmdr:      cmdr,
			stage:     stage,
			shell:     command.IdentifyShell(gen),
			scriptDir: env.ScriptDir,
			appRun:    buildAppRun(gen, env, msg, stage),
		},
		basic.NewMechanism(cmdr),
	}

	return mech, nil
}

//

func (m mechanism) JobScriptOutput(script string, stdin ...interface{}) error {
	if m.cmdr.SigtermReceived() {
		return nil
	}

	appScript, err := m.runScript(script)
	if err == nil {
		err = m.PipeOutput(utilities.PrepRun(appScript, stdin))
	}

	return err
}

func (m mechanism) JobScriptReturn(script string, stdin ...interface{}) (string, error) {
	if m.cmdr.SigtermReceived() {
		return "", nil
	}

	var out string
	appScript, err := m.runScript(script)
	if err == nil {
		out, err = m.ReturnOutput((utilities.PrepRun(appScript, stdin)))
	}

	return out, err
}

//

func (m mechanism) runScript(script string) (string, error) {
	var sb strings.Builder

	sb.WriteString("#!" + m.shell + "\n")
	sb.WriteString(m.appRun)
	sb.WriteString(" ")
	sb.WriteString(script)

	filename := fmt.Sprintf("%s/%v-apptainer.bash", m.scriptDir, m.stage)
	err := usertools.CreateScript(filename, sb.String())

	return filename, err
}
