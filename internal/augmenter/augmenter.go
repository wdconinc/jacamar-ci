// Package augmenter offers a rule enforced mechanism for updating
// the GitLab generated CI job script to conform to required behaviors.
package augmenter

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/usertools"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/configure"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/logging"
)

const (
	artifactsExp = `gitlab-runner.{1,24}?artifacts\-`
	gitURLExp    = `http[s]{0,1}?://gitlab-ci-token`
	evalExp      = `^[\:\|\s\(\$]{0,8}eval`

	askVar    = `GIT_ASKPASS`
	gitCIUser = `gitlab-ci-token`

	// Minimum functional runner version required to ensure the FF_GIT_URLS_WITHOUT_TOKENS
	// is enabled by default. Please note that any related check should remain support by Jacamar
	// until at the very least the 19.0 version has released.
	gitWithoutTokensMajor = 18
	gitWithoutTokensMinor = 0
)

// JobScript accepts the filepath of a CI job script, the associated sub-stage
// (https://docs.gitlab.com/runner/executors/custom.html#run), and a trusted
// CI_PROJECT_DIR equivalent. These details are used in conjunction with the constraints
// established by the configuration to ingest the script and restructure it accordingly.
// The finalized script is returned in its completion as an un-encoded string.
func JobScript(
	filepath, stage string,
	env envparser.ExecutorEnv,
	gen configure.General,
) (string, error) {
	oldContents, err := openScript(filepath)
	if err != nil {
		return "", err
	}

	// Changes are not required for the prepare_script or in cases where the
	// UnrestrictedCmdline configuration has been enabled.
	if gen.UnrestrictedCmdline || stage == "prepare_script" {
		return strings.Join(oldContents, "\n"), nil
	}

	newContents := make([]string, 0)
	for _, line := range oldContents {
		re := regexp.MustCompile(evalExp)
		if len(re.FindStringSubmatch(line)) > 0 {
			if glstages.PotentialGitStage(stage) {
				newContents = appendGitVariables(newContents, env, stage)
			}
			eval := restrictCmdLine(stage, strings.Split(line, `\n`))
			newContents = append(newContents, strings.Join(eval, `\n`))
		} else {
			newContents = append(newContents, line)
		}
	}

	return strings.Join(newContents, "\n"), nil
}

// CreateGitAskpass safely generates a script for handling Git credentials
// (see https://git-scm.com/docs/gitcredentials) that will provide the token
// back to any git command so long as the GIT_ASKPASS environment variable
// is set.
func CreateGitAskpass(
	env envparser.ExecutorEnv,
	msg logging.Messenger,
	gen configure.General,
) (err error) {
	if !gen.UnrestrictedCmdline {
		file := gitAskpassFile(env)
		err = usertools.GitPassCreation(gen, file, env.JobToken)
		if err == nil && envparser.GitTrace() {
			msg.Stdout("%s script created created: %s", askVar, file)
		}
	}

	return err
}

// CleanupGitAskpass removes the previously creates GIT_ASKPASS related script. Any error
// encountered in the process will be ignored.
func CleanupGitAskpass(env envparser.ExecutorEnv, msg logging.Messenger, gen configure.General) {
	if env.BuildsDir != "" || !gen.UnrestrictedCmdline {
		file := gitAskpassFile(env)
		err := os.Remove(file)
		if err == nil && envparser.GitTrace() {
			msg.Stdout("%s script removed: %s", askVar, file)
		}
	}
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

// appendGitVariables is designed to be call for cases (see potentialGitStage) where a script
// or user action may interact with Git. All modifications are focused on adding Git observed
// environment variables and configuration in the least disruptive way possible while conforming
// to the GitLab generated scripts.
func appendGitVariables(
	newContents []string,
	env envparser.ExecutorEnv,
	stage string,
) []string {
	if glstages.GetSourcesStage(stage) {
		// Due to changes to GitLab script handling we need to attempt to ensure that the
		// 'credential.helper' is enforced or else subsequent Git command may fail. However, because
		// it is not required to function (user would have had to enable global credential store)
		// it will remain optional and as unobtrusive as possible.
		tmpDir, found, err := envparser.GetUserVar(envkeys.TempProjectDir, "qualifiedDir")
		if found && err == nil {
			newContents = append(newContents, []string{
				fmt.Sprintf("mkdir -p '%s/git-template' &> /dev/null || true", tmpDir),
				gitConfigHelpers(tmpDir + "/git-template"),
			}...)
		}

		// Apply optionally in order to support previously created project directories.
		projDir, found, err := envparser.GetUserVar(envkeys.CIProjectDir, "qualifiedDir")
		if found && err == nil {
			newContents = append(newContents, gitConfigHelpers(projDir+"/.git"))
		}
	}

	if !glstages.GetSourcesStage(stage) || !gitWithoutTokensEnabled() {
		// To preserve backwards compatibility we continue to support the addition
		// of the GIT_ASKPASS variable/file in all other cases.
		newContents = append(newContents, fmt.Sprintf(
			"export %s='%s'",
			askVar,
			gitAskpassFile(env),
		))
	}

	return newContents
}

func restrictCmdLine(stage string, eval []string) []string {
	if glstages.GetSourcesStage(stage) && !gitWithoutTokensEnabled() {
		eval = containsAction(eval, gitURLExp, gitRemoveToken)
	}

	if glstages.ArtifactsStage(stage) {
		eval = containsAction(eval, artifactsExp, artifactsExportToken)
	}

	return eval
}

func containsAction(eval []string, expStr string, action func(string) string) []string {
	re := regexp.MustCompile(expStr)
	for i, val := range eval {
		loc := re.FindStringSubmatch(val)
		if len(loc) > 0 {
			eval[i] = action(val)
		}
	}

	return eval
}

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

// gitAskpassFile returns the full path to any credentials script created for the job.
func gitAskpassFile(env envparser.ExecutorEnv) string {
	var sb strings.Builder
	sb.WriteString(env.BuildsDir)
	sb.WriteString("/.credentials/")
	if env.ProjectPath != "" {
		sb.WriteString(env.ProjectPath)
		sb.WriteString("/")
	}
	sb.WriteString("pass")

	return filepath.Clean(sb.String())
}

func gitWithoutTokensEnabled() bool {
	// In testing I've found that these variables only reflect when a user has supplied the feature flag
	// variable and not when defined by an admin (config.toml).
	return envparser.ValidRunnerVersion(gitWithoutTokensMajor, gitWithoutTokensMinor) ||
		envparser.TrueEnvVar(envkeys.UserEnvPrefix+envkeys.FFGitUrlsWithoutTokens)
}

func gitConfigHelpers(dir string) string {
	return fmt.Sprintf(
		"git config -f '%s/config' credential.helper '' &> /dev/null || true",
		dir,
	)
}
