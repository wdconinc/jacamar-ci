// Package runnerinit handles methods associated with initializing the correct RunMechanism
// based upon configuration, stage, and user settings.
package runnerinit

import (
	"fmt"
	"slices"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms/apptainer"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms/basic"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms/charliecloud"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms/podman"
)

const (
	defaultMech   = ""
	podmanMech    = "podman"
	chMech        = "charliecloud"
	apptainerMech = "apptainer"
)

// InitializeUserRunner correctly identifies the target run mechanism based upon configuration and user
// variables to be leveraged in downscoped job execution.
func InitializeUserRunner(
	cmdr command.Commander,
	env envparser.ExecutorEnv,
	gen configure.General,
	msg logging.Messenger,
	stage glstages.Stage,
) (runner runmechanisms.Runner, err error) {
	rm := idUserMech(env, gen, stage, msg)
	switch rm {
	case podmanMech:
		runner, err = podman.NewMechanism(cmdr, env, gen, msg, stage)
	case chMech:
		runner, err = charliecloud.NewMechanism(cmdr, env, gen, msg, stage)
	case apptainerMech:
		runner, err = apptainer.NewMechanism(cmdr, env, gen, msg, stage)
	case defaultMech:
		runner = basic.NewMechanism(cmdr)
	default:
		err = fmt.Errorf(
			"unknown run mechanism '%s' proposed",
			rm,
		)
	}

	return
}

// PrepareRunner supports actions during the prepare_exec stage for non-standard RunMechanism that
// require additional validation/setup even if they are not directly being invoked.
func PrepareRunner(
	env envparser.ExecutorEnv,
	gen configure.General,
	msg logging.Messenger,
	run runmechanisms.Runner,
	stage glstages.Stage,
) (err error) {
	switch idUserMech(env, gen, stage, msg) {
	case podmanMech:
		err = podman.PrepSetup(env, gen, msg, run)
	case chMech:
		err = charliecloud.PrepSetup(env, gen, msg, run)
	case apptainerMech:
		err = apptainer.PrepSetup(env, gen, msg, run)
	}

	return
}

func idUserMech(
	env envparser.ExecutorEnv,
	gen configure.General,
	stage glstages.Stage,
	msg logging.Messenger,
) string {
	allowedMechs := gen.RunMechanisms
	if len(allowedMechs) == 0 {
		allowedMechs = []string{gen.RunMechanism}
	}

	if gen.ForceMechanism {
		return allowedMechs[0]
	} else if allowedMechs[0] == defaultMech {
		return defaultMech
	} else if envparser.TrueEnvUserVar(envkeys.JacamarNoMechanism) {
		return defaultMech
	}

	tarMech := allowedMechs[0]

	val, found, err := envparser.GetUserVar(envkeys.JacamarRunMechanism, "alpha")
	if err != nil && stage.PrepareExecStage() {
		msg.Warn(fmt.Sprintf("Invalid value detected for %s", envkeys.JacamarRunMechanism))
	} else if found {
		val = strings.ToLower(val)
		if !slices.Contains(allowedMechs, val) {
			msg.Warn("Unsupported %s mechanism proposed", val)
		} else {
			tarMech = val
		}
	}

	return examineTarget(env, tarMech)
}

func examineTarget(env envparser.ExecutorEnv, tar string) string {
	// Defer to underlying implementations to identify if the proposed mechanism
	// will be used based upon the known elements of the job context.
	switch tar {
	case podmanMech:
		if checkProposeMechanism(env) {
			return podmanMech
		}
	case chMech:
		if checkProposeMechanism(env) {
			return chMech
		}
	case apptainerMech:
		if checkProposeMechanism(env) {
			return apptainerMech
		}
	}

	return defaultMech
}

// checkProposeMechanism identifies if the container option can be used as a
// run_mechanism based upon the established environment.
func checkProposeMechanism(env envparser.ExecutorEnv) bool {
	if env.ImageName != "" {
		return true
	}

	return env.Image.Name != ""
}
