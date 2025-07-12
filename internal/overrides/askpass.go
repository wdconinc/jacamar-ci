package overrides

import (
	"fmt"
	"os"
	"regexp"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/usertools"
)

const (
	credentialExp = `credential\.interactive\s(false|never)` // #nosec: G101
)

type askpass struct {
	gen configure.General
	msg logging.Messenger

	jobToken  string
	scriptDir string
	stage     glstages.Stage

	ffCredentials bool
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

		ffCredentials: c.gen.FFGitInteractive || envparser.TrueEnvUserVar(envkeys.FFGitInteractive),
	})
}

func (a askpass) ScriptPreAppend() []string {
	if a.stage.PotentialGitStage() {
		return []string{
			fmt.Sprintf("export %s='%s'", envkeys.GitAskpass, a.filename()),
		}
	}

	return []string{}
}

func (a askpass) ModifyEval(eval string) string {
	if a.stage.GetSourcesStage() && a.ffCredentials {
		// In newer versions of Git you can observe that GIT_ASKPASS is not invoked when the
		// interactive credentials are disabled (https://github.com/git/git/blob/master/credential.c#L264).
		e := containsAction(
			splitEval(eval),
			credentialExp,
			func(s string) string {
				re := regexp.MustCompile(credentialExp)
				return re.ReplaceAllString(s, "credential.interactive true")
			},
		)

		return joinEval(e)
	}

	return eval
}

func (a askpass) PreRunExec() {
	if a.stage.GetSourcesStage() {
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
