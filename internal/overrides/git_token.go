package overrides

import (
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
)

const (
	gitCIUser = `gitlab-ci-token`
	gitURLExp = `http[s]{0,1}?://gitlab-ci-token`
)

type gitToken struct {
	stage glstages.Stage
}

func gitTokenInit(c cfg, i []Overrider) []Overrider {
	// In this scenario we can safely rely on GitLab's implementation to avoid
	// potentially exposing tokens via proc.
	if c.gen.UnrestrictedCmdline || gitWithoutTokensEnabled() {
		return i
	}

	return append(i, gitToken{stage: c.stage})
}

func (gitToken) ScriptPreAppend() []string {
	return []string{}
}

func (g gitToken) ModifyEval(eval string) string {
	if g.stage.GetSourcesStage() {
		e := containsAction(splitEval(eval), gitURLExp, gitRemoveToken)
		return joinEval(e)
	}

	return eval
}

func (gitToken) PreRunExec() {
	// No action required.
}

func (gitToken) JobCleanup() {
	// No action required.
}

//

// gitRemoveToken parses any provided git command for a token in the https:// url
// and removes it. Example url where the goal is to remove 'ciJobToken':
// "https://gitlab-ci-token:ciJobToken@gitlab.example.com/user/scratch-space.git"
func gitRemoveToken(s string) string {
	i := strings.Index(s, gitCIUser)
	if i == -1 {
		return s
	}

	j := strings.Index(s[i:], "@")
	if i > -1 && j > -1 {
		pre := s[:i]
		post := (s[i:])[j+1:]
		s = pre + post
	}

	return s
}

func gitWithoutTokensEnabled() bool {
	// In testing I've found that these variables only reflect when a user has supplied the
	// feature flag variable and not when defined by an admin (config.toml). We should not
	// rely on this being enabled by default (in GitLab v18.0) since it could technically
	// be disabled.
	return envparser.TrueEnvVar(envkeys.UserEnvPrefix + envkeys.FFGitUrlsWithoutTokens)
}
