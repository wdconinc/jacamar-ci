package augmenter

import (
	"bytes"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/configure"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_logging"
	jacamartst "gitlab.com/ecp-ci/jacamar-ci/tools/jacamar-testing"
)

type rTests struct {
	stage     string
	filepath  string
	gen       configure.General
	env       envparser.ExecutorEnv
	targetEnv map[string]string

	mockSomething func(*testing.T, string)

	assertError  func(*testing.T, error)
	assertString func(*testing.T, string)
	assertSlice  func(*testing.T, []string)
}

func Test_constExpressions(t *testing.T) {
	expressions := []string{
		artifactsExp,
		gitURLExp,
		evalExp,
	}

	for _, v := range expressions {
		_, err := regexp.Compile(v)
		assert.NoError(t, err)
	}
}

func Test_JobScript(t *testing.T) {
	tests := map[string]rTests{
		"nonexistent filepath provided": {
			filepath:    t.TempDir() + "/file.missing",
			stage:       glstages.PrepareScriptStr,
			assertError: jacamartst.AssertError,
		},
		"existing prepare_script, ensure no changes are made currently": {
			filepath:    "../../test/testdata/job-scripts/prepare_script",
			stage:       glstages.PrepareScriptStr,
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
			stage:    glstages.BuildScriptStr,
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID: "202",
				},
				StatefulEnv: envparser.StatefulEnv{
					BuildsDir: "/builds/0/test",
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
					"/builds/0/test/.credentials/pass\n",
					string(out),
					"expected variables not removed",
				)
			},
		},
		"modify pre 18.0 get_sources scripts to remove token from urls": {
			filepath: "../../test/testdata/job-scripts/get_sources_pre_18",
			stage:    glstages.GetSourcesStr,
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
			stage:    glstages.DownloadArtifactsStr,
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
			stage:    glstages.DownloadArtifactsStr,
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
			stage:    glstages.StepScriptStr,
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID: "606",
				},
				StatefulEnv: envparser.StatefulEnv{
					BuildsDir: "/builds/0/test",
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
				assert.Equal(t, "/builds/0/test/.credentials/pass\n", string(out))
			},
		},
		"git config command": {
			targetEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.TempProjectDir: "/ci/dir",
				envkeys.UserEnvPrefix + envkeys.CIProjectDir:   "/builds/dir",
			},
			filepath: "../../test/testdata/job-scripts/get_sources_default",
			stage:    glstages.GetSourcesStr,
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
				assert.Contains(t, s, "git config -f '/builds/dir/git-template/config' credential.helper ''")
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

			got, err := JobScript(tt.filepath, tt.stage, tt.env, tt.gen)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertString != nil {
				tt.assertString(t, got)
			}
		})
	}
}

func TestCreateGitAskpass(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	t.Setenv("CUSTOM_ENV_GIT_TRACE", "1")

	msg := mock_logging.NewMockMessenger(ctrl)
	msg.EXPECT().Stdout("%s script created created: %s", askVar, gomock.Any()).AnyTimes()

	tempDir := t.TempDir()
	_ = os.Mkdir(tempDir+"/.credentials", 0700)

	tests := map[string]rTests{
		"a .credentials directory does not exists": {
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID:    "101",
					JobToken: "abc123",
				},
				StatefulEnv: envparser.StatefulEnv{
					BuildsDir: tempDir + "/",
				},
			},
			assertError: jacamartst.AssertNoError,
		},
		"generate valid credentials script (password)": {
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID:    "202",
					JobToken: "T0k3n",
				},
				StatefulEnv: envparser.StatefulEnv{
					BuildsDir: tempDir,
				},
			},
			assertError: jacamartst.AssertNoError,
			assertString: func(t *testing.T, s string) {
				cmd := exec.Command("bash", s, "Password")
				out, err := cmd.CombinedOutput()
				assert.NoError(t, err, "error attempting to execute generated script")
				assert.Equal(t, "T0k3n\n", string(out))
			},
		},
		"generate valid credentials script (username)": {
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID:    "202",
					JobToken: "T0k3n",
				},
				StatefulEnv: envparser.StatefulEnv{
					BuildsDir: tempDir,
				},
			},
			assertError: jacamartst.AssertNoError,
			assertString: func(t *testing.T, s string) {
				cmd := exec.Command("bash", s, "Username")
				out, err := cmd.CombinedOutput()
				assert.NoError(t, err, "error attempting to execute generated script")
				assert.Equal(t, "gitlab-ci-token\n", string(out))
			},
		},
		"overwrite an existing valid credentials script": {
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID:    "303",
					JobToken: "NEW_T0k3n",
				},
				StatefulEnv: envparser.StatefulEnv{
					BuildsDir: tempDir,
				},
			},
			assertError: jacamartst.AssertNoError,
			assertString: func(t *testing.T, s string) {
				cmd := exec.Command("bash", s, "Password")
				out, err := cmd.CombinedOutput()
				assert.NoError(t, err, "error attempting to execute generated script")
				assert.Equal(t, "NEW_T0k3n\n", string(out))
			},
		},
		"UnrestrictedCmdline enabled": {
			gen: configure.General{
				UnrestrictedCmdline: true,
			},
			assertError: jacamartst.AssertNoError,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if tt.mockSomething != nil {
				tt.mockSomething(t, tt.env.StatefulEnv.BuildsDir)
			}

			err := CreateGitAskpass(tt.env, msg, tt.gen)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}

			if tt.assertString != nil {
				// Overload in this case to support file verification.
				tt.assertString(t, gitAskpassFile(tt.env))
			}
		})
	}
}

func Test_CleanupGitAskPass(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	t.Run("file removed, GIT_TRACE", func(t *testing.T) {
		t.Setenv("CUSTOM_ENV_GIT_TRACE", "1")

		env := envparser.ExecutorEnv{
			StatefulEnv: envparser.StatefulEnv{
				BuildsDir: t.TempDir(),
			},
			RequiredEnv: envparser.RequiredEnv{
				JobToken: "T0k3n",
			},
		}

		m := mock_logging.NewMockMessenger(ctrl)
		m.EXPECT().Stdout(gomock.Any(), askVar, gomock.Any()).Times(2)

		err := CreateGitAskpass(env, m, configure.General{})
		assert.NoError(t, err, "CreateGitAskpass")

		CleanupGitAskpass(env, m, configure.General{})
	})

	t.Run("no builds directory defined (lacking state)", func(t *testing.T) {
		// Nothing should occur...
		CleanupGitAskpass(envparser.ExecutorEnv{}, nil, configure.General{})
	})

	t.Run("script augmenter disabled", func(t *testing.T) {
		// Nothing should occur...
		CleanupGitAskpass(envparser.ExecutorEnv{}, nil, configure.General{
			UnrestrictedCmdline: true,
		})
	})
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

func Test_containsAction(t *testing.T) {
	t.Run("working example", func(t *testing.T) {
		eval := []string{
			"Hello",
			"example",
		}

		got := containsAction(eval, `[hH]ello`, func(s string) string { return "World!" })

		assert.Len(t, got, 2)
		assert.Equal(t, "World!", got[0])
		assert.Equal(t, "example", got[1])
	})
}

func Test_gitRemoveToken(t *testing.T) {
	tests := map[string]struct {
		s    string
		want string
	}{
		"receive generic https url": {
			s:    "https://gitlab-ci-token:ciJobToken@gitlab.example.com/user/scratch-space.git",
			want: "https://gitlab.example.com/user/scratch-space.git",
		},
		"receive generic http url": {
			s:    "http://gitlab-ci-token:ciJobToken@gitlab.example.com/user/scratch-space.git",
			want: "http://gitlab.example.com/user/scratch-space.git",
		},
		"job token has already been removed": {
			s:    "http://gitlab-ci-token@gitlab.example.com/user/scratch-space.git",
			want: "http://gitlab.example.com/user/scratch-space.git",
		},
		"unknown url w/creds encountered": {
			s:    "http://bot:test@gitlab.example.com/user/scratch-space.git",
			want: "http://bot:test@gitlab.example.com/user/scratch-space.git",
		},
		"missing schema": {
			s:    "gitlab-ci-token:ciJobToken@gitlab.example.com/user/scratch-space.git",
			want: "gitlab.example.com/user/scratch-space.git",
		},
		"no credentials": {
			s:    "https://gitlab.example.com/user/ci-scratch-space.git",
			want: "https://gitlab.example.com/user/ci-scratch-space.git",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := gitRemoveToken(tt.s); got != tt.want {
				t.Errorf("gitRemoveToken() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_artifactsExportToken(t *testing.T) {
	tests := map[string]struct {
		s    string
		want string
	}{
		"upload command": {
			s:    `gitlab-runner artifacts-uploader --url $\'https://gitlab.example.com/\' --token ciJobToken --id 12`,
			want: `gitlab-runner artifacts-uploader --url $\'https://gitlab.example.com/\' --id 12`,
		},
		"downloader command": {
			s:    `gitlab-runner artifacts-downloader --token ciJobToken`,
			want: `gitlab-runner artifacts-downloader`,
		},
		"old upload command": {
			s:    `$\'gitlab-runner\' "artifacts-uploader" "--url" "https://gitlab.example.com/" "--token" "ciJobToken" "--id" "12"`,
			want: `$\'gitlab-runner\' "artifacts-uploader" "--url" "https://gitlab.example.com/" "--id" "12"`,
		},
		"old downloader command": {
			s:    `$\'gitlab-runner\' "artifacts-downloader" "--token" "ciJobToken"`,
			want: `$\'gitlab-runner\' "artifacts-downloader"`,
		},
		"old uploader command, no token": {
			s:    `$\'gitlab-runner\' "artifacts-uploader" "--url" "https://gitlab.example.com/" "--id" "12"`,
			want: `$\'gitlab-runner\' "artifacts-uploader" "--url" "https://gitlab.example.com/" "--id" "12"`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := artifactsExportToken(tt.s); got != tt.want {
				t.Errorf("artifactsExportToken() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_gitAskpassFile(t *testing.T) {
	t.Run("ensure default credentials folder returned", func(t *testing.T) {
		got := gitAskpassFile(envparser.ExecutorEnv{
			StatefulEnv: envparser.StatefulEnv{
				BuildsDir:   "/builds/dir/",
				ProjectPath: "group/sub/project",
			},
			RequiredEnv: envparser.RequiredEnv{
				JobID: "101",
			},
		})
		assert.Equal(t, "/builds/dir/.credentials/group/sub/project/pass", got, "no suffix provided")
	})
}
