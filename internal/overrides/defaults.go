package overrides

import (
	"fmt"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/envparser"
)

const (
	artifactsExp = `gitlab-runner.{1,24}?artifacts\-`
	rmConfigExp  = `^rm\s-(r|f).*/.git/config$`
)

type defaults struct {
	env   envparser.ExecutorEnv
	stage string
}

func defaultInit(c cfg, i []Overrider) []Overrider {
	// Changes are not required for the prepare_script or in cases where the
	// UnrestrictedCmdline configuration has been enabled.
	if c.gen.UnrestrictedCmdline || glstages.PrepareScriptStage(c.stage) {
		return i
	}

	return append(i, defaults{
		env:   c.env,
		stage: c.stage,
	})
}

func (d defaults) ScriptPreAppend() []string {
	if glstages.GetSourcesStage(d.stage) {
		return d.getSourcesActions()
	}

	return []string{}
}

func (d defaults) ModifyEval(eval string) string {
	if glstages.ArtifactsStage(d.stage) {
		e := containsAction(splitEval(eval), artifactsExp, artifactsExportToken)
		return joinEval(e)
	} else if glstages.GetSourcesStage(d.stage) {
		e := containsAction(
			splitEval(eval),
			rmConfigExp,
			func(s string) string { return s + "-override" },
		)

		return joinEval(e)
	}

	return eval
}

func (defaults) PreRunExec() {}

func (defaults) JobCleanup() {}

//

// artifactsExportToken removes the use of --token to provide a token to the
// artifact uploader/downloader and instead relies on export (Bash).
func artifactsExportToken(s string) string {
	split := strings.Split(s, " ")

	var jobToken string
	newCmd := make([]string, 0)

	for k, v := range split {
		if strings.Contains(v, "--token") {
			jobToken = split[k+1]
			continue
		} else if jobToken != "" {
			jobToken = ""
			continue
		}

		newCmd = append(newCmd, v)
	}

	return strings.Join(newCmd, " ")
}

func (d defaults) getSourcesActions() []string {
	contents := make([]string, 0)

	tmpDir, found, err := envparser.GetUserVar(envkeys.TempProjectDir, "qualifiedDir")
	if found && err == nil {
		contents = append(contents, []string{
			fmt.Sprintf("mkdir -p '%s/git-template' &> /dev/null || true", tmpDir),
			gitConfigHelpers(tmpDir + "/git-template"),
		}...)
	}

	// Due to changes to GitLab script handling we need to attempt to ensure that the
	// 'credential.helper' is enforced or else subsequent Git command may fail.
	projDir, found, err := envparser.GetUserVar(envkeys.CIProjectDir, "qualifiedDir")
	if found && err == nil {
		contents = append(contents, []string{
			fmt.Sprintf("rm -f %s/.git/config", projDir),
			gitConfigHelpers(projDir + "/.git"),
		}...)
	}

	return contents
}

func gitConfigHelpers(dir string) string {
	return fmt.Sprintf(
		"git config -f '%s/config' credential.helper '' &> /dev/null || true",
		dir,
	)
}
