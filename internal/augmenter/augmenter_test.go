package augmenter

import (
	"bytes"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/overrides"
	jacamartst "gitlab.com/ecp-ci/jacamar-ci/tools/jacamar-testing"
)

type rTests struct {
	stage     glstages.Stage
	input     string
	filepath  string
	gen       configure.General
	env       envparser.ExecutorEnv
	targetEnv map[string]string

	mockSomething func(*testing.T, string)

	assertError  func(*testing.T, error)
	assertString func(*testing.T, string)
	assertSlice  func(*testing.T, []string)
}

func Test_JobScript(t *testing.T) {
	tests := map[string]rTests{
		"nonexistent filepath provided": {
			filepath:    t.TempDir() + "/file.missing",
			stage:       glstages.PrepareScript,
			assertError: jacamartst.AssertError,
		},
		"existing prepare_script, ensure no changes are made currently": {
			filepath:    "../../test/testdata/job-scripts/prepare_script",
			stage:       glstages.PrepareScript,
			assertError: jacamartst.AssertNoError,
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, `#!/usr/bin/env bash

trap exit 1 TERM

if set -o | grep pipefail > /dev/null; then set -o pipefail; fi; set -o errexit
set +o noclobber
: | eval $'echo "Running on $(hostname)..."\n'
exit 0
`, s)
			},
		},
		"verify GIT_ASKPASS variable set for job script": {
			filepath: "../../test/testdata/job-scripts/askpass_test",
			stage:    glstages.BuildScript,
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID: "202",
				},
				StatefulEnv: envparser.StatefulEnv{
					BuildsDir: "/builds/0/test",
					ScriptDir: "/scripts/0/test",
				},
			},
			assertError: jacamartst.AssertNoError,
			assertString: func(t *testing.T, s string) {
				cmd := exec.Command("bash")
				cmd.Stdin = bytes.NewBufferString(s)
				out, err := cmd.CombinedOutput()
				assert.NoError(t, err, "functional script expected")
				assert.Equal(
					t,
					"/scripts/0/test/pass\n",
					string(out),
					"expected variables not removed",
				)
			},
		},
		"modify pre 18.0 get_sources scripts to remove token from urls": {
			filepath: "../../test/testdata/job-scripts/get_sources_pre_18",
			stage:    glstages.GetSources,
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID: "303",
				},
				StatefulEnv: envparser.StatefulEnv{
					BuildsDir: "/builds/0/test",
					ScriptDir: "/scripts/0/test",
				},
			},
			assertError: jacamartst.AssertNoError,
			assertString: func(t *testing.T, s string) {
				re := regexp.MustCompile(
					`origin \$\\'https:\/\/gitlab\.example\.com\/user\/ci-scratch-space\.git\\\'`,
				)
				match := re.FindAllStringIndex(s, -1)
				assert.Equal(
					t,
					2,
					len(match),
					"expected that two add remote commands have been updated",
				)
			},
		},
		"token removed from artifacts_download": {
			filepath: "../../test/testdata/job-scripts/artifacts_download",
			stage:    glstages.DownloadArtifacts,
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID: "404",
				},
			},
			assertError: jacamartst.AssertNoError,
			assertString: func(t *testing.T, s string) {
				assert.False(
					t,
					strings.Contains(s, "--token"),
					"no --token argument should be found",
				)
			},
		},
		"token removed from artifacts_upload": {
			filepath: "../../test/testdata/job-scripts/artifacts_upload",
			stage:    glstages.DownloadArtifacts,
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID: "404",
				},
			},
			assertError: jacamartst.AssertNoError,
			assertString: func(t *testing.T, s string) {
				assert.False(
					t,
					strings.Contains(s, "--token"),
					"no --token argument should be found",
				)
			},
		},
		"verify GIT_ASKPASS variable set for job step_script": {
			filepath: "../../test/testdata/job-scripts/askpass_test",
			stage:    glstages.StepScript,
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID: "606",
				},
				StatefulEnv: envparser.StatefulEnv{
					BuildsDir: "/builds/0/test",
					ScriptDir: "/scripts/0/test",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertString: func(t *testing.T, s string) {
				cmd := exec.Command("bash")
				cmd.Stdin = bytes.NewBufferString(s)
				out, err := cmd.CombinedOutput()
				assert.NoError(t, err, "functional script expected")
				assert.Equal(t, "/scripts/0/test/pass\n", string(out))
			},
		},
		"git config command": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.TempProjectDir: "/ci/dir",
				envkeys.UserEnvPrefix + envkeys.CIProjectDir:   "/builds/dir",
			},
			filepath: "../../test/testdata/job-scripts/get_sources_default",
			stage:    glstages.GetSources,
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID: "303",
				},
				StatefulEnv: envparser.StatefulEnv{
					BuildsDir: "/builds/0/test",
				},
			},
			assertError: jacamartst.AssertNoError,
			assertString: func(t *testing.T, s string) {
				assert.Contains(t, s, "git config -f '/ci/dir/git-template/config' credential.helper ''")
				assert.Contains(t, s, "git config -f '/builds/dir/.git/config' credential.helper ''")
			},
		},
		"move rm .git/config": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.TempProjectDir: "/ci/dir",
				envkeys.UserEnvPrefix + envkeys.CIProjectDir:   "/builds/dir",
			},
			filepath: "../../test/testdata/job-scripts/get_sources_default",
			stage:    glstages.GetSources,
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID: "303",
				},
				StatefulEnv: envparser.StatefulEnv{
					BuildsDir: "/builds/0/test",
				},
			},
			assertError: jacamartst.AssertNoError,
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, strings.Count(s, "rm -f /builds/dir/.git/config"), 1)
				assert.Equal(t, strings.Count(s, ".git/config-override"), 1)
			},
		},
		"git credentials FF": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.TempProjectDir:   "/ci/dir",
				envkeys.UserEnvPrefix + envkeys.CIProjectDir:     "/builds/dir",
				envkeys.UserEnvPrefix + envkeys.FFGitInteractive: "true",
			},
			filepath: "../../test/testdata/job-scripts/get_sources_default",
			stage:    glstages.GetSources,
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID: "303",
				},
				StatefulEnv: envparser.StatefulEnv{
					BuildsDir: "/builds/0/test",
				},
			},
			assertError: jacamartst.AssertNoError,
			assertString: func(t *testing.T, s string) {
				assert.Contains(t, s, "credential.interactive true")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if tt.mockSomething != nil {
				tt.mockSomething(t, tt.filepath)
			}
			for k, v := range tt.targetEnv {
				t.Setenv(k, v)
			}

			over := overrides.Initialize(tt.stage, tt.env, tt.gen)

			got, err := JobScript(tt.filepath, tt.stage, tt.env, tt.gen, over)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertString != nil {
				tt.assertString(t, got)
			}
		})
	}
}

func Test_openScript(t *testing.T) {
	tests := map[string]rTests{
		"nonexistent filepath provided": {
			filepath:    t.TempDir() + "/file.missing",
			assertError: jacamartst.AssertError,
		},
		"simple, existing prepare_script": {
			filepath:    "../../test/testdata/job-scripts/prepare_script",
			assertError: jacamartst.AssertNoError,
			assertSlice: func(t *testing.T, s []string) {
				assert.Equal(t, "#!/usr/bin/env bash", s[0])
				assert.Equal(t, "", s[1])
				assert.Equal(t, "exit 0", s[7])
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := openScript(tt.filepath)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertSlice != nil {
				tt.assertSlice(t, got)
			}
		})
	}
}
