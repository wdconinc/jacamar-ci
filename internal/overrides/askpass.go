package overrides

import (
	"fmt"
	"os"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/usertools"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/configure"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/logging"
)

type askpass struct {
	gen configure.General
	msg logging.Messenger

	jobToken  string
	scriptDir string
	stage     string
}

func askpassInit(c cfg, i []Overrider) []Overrider {
	if c.gen.UnrestrictedCmdline {
		return i
	}

	return append(i, askpass{
		gen: c.gen,
		msg: logging.NewMessenger(),

		jobToken:  c.env.JobToken,
		scriptDir: c.env.ScriptDir,
		stage:     c.stage,
	})
}

func (a askpass) ScriptPreAppend() []string {
	if glstages.PotentialGitStage(a.stage) {
		return []string{
			fmt.Sprintf("export %s='%s'", envkeys.GitAskpass, a.filename()),
		}
	}

	return []string{}
}

func (askpass) ModifyEval(eval string) string { return eval }

func (a askpass) PreRunExec() {
	if glstages.GetSourcesStage(a.stage) {
		a.create()
	}
}

func (a askpass) JobCleanup() {
	// There exists edge cases where a builds directory could be empty during
	// cleanup, avoid removing non-existent files in such cases.
	if a.scriptDir != "" {
		file := a.filename()
		err := os.Remove(file)
		if err == nil && envparser.GitTrace() {
			a.msg.Stdout("%s script removed: %s", envkeys.GitAskpass, file)
		}
	}
}

//

// createFile safely generates a script for handling Git credentials
// (see https://git-scm.com/docs/gitcredentials) that will provide the token
// back to any git command so long as the GIT_ASKPASS environment variable is set.
func (a askpass) create() {
	filename := a.filename()
	err := usertools.GitPassCreation(a.gen, filename, a.jobToken)
	if err == nil && envparser.GitTrace() {
		a.msg.Stdout("%s script created: %s", envkeys.GitAskpass, filename)
	} else if err != nil {
		a.msg.Warn("failed to create %s script: %s", envkeys.GitAskpass, err.Error())
	}
}

// filename returns the full path to any credentials script created for the job.
func (a askpass) filename() string {
	return a.scriptDir + "/pass"
}
