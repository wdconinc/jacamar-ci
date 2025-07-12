// Package augmenter offers a rule enforced mechanism for updating
// the GitLab generated CI job script to conform to required behaviors.
package augmenter

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/overrides"
)

const (
	artifactsExp = `gitlab-runner.{1,24}?artifacts\-`
	evalExp      = `^[\:\|\s\(\$]{0,8}eval`
)

// JobScript accepts the filepath of a CI job script, the associated sub-stage
// (https://docs.gitlab.com/runner/executors/custom.html#run), and a trusted
// CI_PROJECT_DIR equivalent. These details are used in conjunction with the constraints
// established by the configuration to ingest the script and restructure it accordingly.
// The finalized script is returned in its completion as an un-encoded string.
func JobScript(
	filepath string,
	stage glstages.Stage,
	env envparser.ExecutorEnv,
	gen configure.General,
	over overrides.Overrider,
) (string, error) {
	oldContents, err := openScript(filepath)
	if err != nil {
		return "", err
	}

	newContents := make([]string, 0)
	for _, line := range oldContents {
		re := regexp.MustCompile(evalExp)
		if len(re.FindStringSubmatch(line)) > 0 {
			newContents = append(newContents, over.ScriptPreAppend()...)
			newContents = append(newContents, over.ModifyEval(line))
		} else {
			newContents = append(newContents, line)
		}
	}

	return strings.Join(newContents, "\n"), nil
}

//

func openScript(path string) (s []string, err error) {
	b, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return
	}
	s = strings.Split(string(b), "\n")

	return
}
