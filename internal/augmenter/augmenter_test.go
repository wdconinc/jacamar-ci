package augmenter

import (
	"bytes"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/pkg/configure"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_logging"
)

type rTests struct {
	stage    string
	filepath string
	gen      configure.General
	env      envparser.ExecutorEnv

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

func TestRules_JobScript(t *testing.T) {
	tests := map[string]rTests{
		"nonexistent filepath provided": {
			filepath: t.TempDir() + "/file.missing",
			stage:    "prepare_script",
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"existing prepare_script, ensure no changes are made currently": {
			filepath: "../../test/testdata/job-scripts/prepare_script",
			stage:    "prepare_script",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, `#!/usr/bin/env bash

set -eo pipefail
set +o noclobber
: | eval $'echo "Running on $(hostname)..."\n'
exit 0
`, s)
			},
		},
		"verify GIT_ASKPASS variable set for job script": {
			filepath: "../../test/testdata/job-scripts/askpass_test",
			stage:    "build_script",
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID: "202",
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
				assert.Equal(
					t,
					"/builds/0/test/.credentials/pass\n",
					string(out),
					"expected variables not removed",
				)
			},
		},
		"modify get_sources scripts to remove token from URLs - default no FF": {
			filepath: "../../test/testdata/job-scripts/get_sources_default",
			stage:    "get_sources",
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID: "303",
				},
				StatefulEnv: envparser.StatefulEnv{
					BuildsDir: "/builds/0/test",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertString: func(t *testing.T, s string) {
				re := regexp.MustCompile(
					`"origin"\s"https://gitlab\.example\.com/user/scratch-space\.git"`,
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
		"ensure that --token has been removed from artifact command": {
			filepath: "../../test/testdata/job-scripts/get_sources_default",
			stage:    "download_artifacts",
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID: "404",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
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
			stage:    "step_script",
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
		"modify get_sources scripts to remove token from URLs - EVAL FF": {
			filepath: "../../test/testdata/job-scripts/get_sources_eval_ff",
			stage:    "get_sources",
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID: "303",
				},
				StatefulEnv: envparser.StatefulEnv{
					BuildsDir: "/builds/0/test",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertString: func(t *testing.T, s string) {
				re := regexp.MustCompile(
					`"origin"\s"https://gitlab\.example\.com/user/scratch-space\.git"`,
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
		"modify get_sources scripts to remove token from URLs - BASH EXIT FF": {
			filepath: "../../test/testdata/job-scripts/get_sources_exit_ff",
			stage:    "get_sources",
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID: "303",
				},
				StatefulEnv: envparser.StatefulEnv{
					BuildsDir: "/builds/0/test",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertString: func(t *testing.T, s string) {
				re := regexp.MustCompile(
					`"origin"\s"https://gitlab\.example\.com/user/scratch-space\.git"`,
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
		"modify get_sources scripts to remove token from URLs - default no FF  ": {
			filepath: "../../test/testdata/job-scripts/get_sources_v16_ff",
			stage:    "get_sources",
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID: "303",
				},
				StatefulEnv: envparser.StatefulEnv{
					BuildsDir: "/builds/0/test",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertString: func(t *testing.T, s string) {
				re := regexp.MustCompile(
					`https://gitlab\.example\.com/user/scratch-space\.git`,
				)
				match := re.FindAllStringIndex(s, -1)
				assert.Equal(
					t,
					3,
					len(match),
					"expected that two add remote commands have been updated",
				)
			},
		},
		"modify artifact downloader scripts to remove token from command": {
			filepath: "../../test/testdata/job-scripts/artifact_download_v16",
			stage:    "download_artifacts",
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID: "123456",
				},
				StatefulEnv: envparser.StatefulEnv{
					BuildsDir: "/builds/0/test",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertString: func(t *testing.T, s string) {
				re := regexp.MustCompile(
					`gitlab-runner.*artifacts-downloader.*--token\sciJobToken`,
				)
				match := re.FindAllStringIndex(s, -1)
				assert.Equal(
					t,
					0,
					len(match),
					"expected that two add remote commands have been updated",
				)
			},
		},
		"modify artifact uploader scripts to remove token from command": {
			filepath: "../../test/testdata/job-scripts/artifact_upload_v16",
			stage:    "upload_artifacts_on_failure",
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID: "123456",
				},
				StatefulEnv: envparser.StatefulEnv{
					BuildsDir: "/builds/0/test",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertString: func(t *testing.T, s string) {
				re := regexp.MustCompile(
					`gitlab-runner.*artifacts-uploader.*--token\sciJobToken`,
				)
				match := re.FindAllStringIndex(s, -1)
				assert.Equal(
					t,
					0,
					len(match),
					"expected that two add remote commands have been updated",
				)
			},
		},
		"verify GIT_CONFIG_COUNT variable skipped if encountered": {
			filepath: "../../test/testdata/job-scripts/git_config_skip",
			stage:    "step_script",
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID: "123",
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
				assert.Equal(t, "2\n", string(out))
			},
		},
		"verify GIT_CONFIG_KEY variable set for job step_script": {
			filepath: "../../test/testdata/job-scripts/git_config_test",
			stage:    "step_script",
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					JobID: "123",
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
				assert.Equal(t, "credential.helper\n", string(out))
			},
		},
		"skip GIT_CONFIG_KEY variable for unrestricted": {
			filepath: "../../test/testdata/job-scripts/git_config_test",
			stage:    "step_script",
			gen: configure.General{
				UnrestrictedCmdline: true,
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertString: func(t *testing.T, s string) {
				assert.NotContains(t, s, "GIT_CONFIG_COUNT")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if tt.mockSomething != nil {
				tt.mockSomething(t, tt.filepath)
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

func Test_openScript(t *testing.T) {
	tests := map[string]rTests{
		"nonexistent filepath provided": {
			filepath: t.TempDir() + "/file.missing",
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"simple, existing prepare_script": {
			filepath: "../../test/testdata/job-scripts/prepare_script",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertSlice: func(t *testing.T, s []string) {
				assert.Equal(t, "#!/usr/bin/env bash", s[0])
				assert.Equal(t, "", s[1])
				assert.Equal(t, "exit 0", s[5])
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

func TestCreateGitAskpass(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	_ = os.Setenv("CUSTOM_ENV_GIT_TRACE", "1")
	defer func() { _ = os.Unsetenv("CUSTOM_ENV_GIT_TRACE") }()

	msg := mock_logging.NewMockMessenger(ctrl)
	msg.EXPECT().Stdout("GIT_ASKPASS script created created: %s", gomock.Any()).AnyTimes()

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
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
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
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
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
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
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
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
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
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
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

func Test_gitRemoveToken(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{
			name: "receive generic https url",
			s:    "https://gitlab-ci-token:ciJobToken@gitlab.example.com/user/scratch-space.git",
			want: "https://gitlab.example.com/user/scratch-space.git",
		}, {
			name: "receive generic http url",
			s:    "http://gitlab-ci-token:ciJobToken@gitlab.example.com/user/scratch-space.git",
			want: "http://gitlab.example.com/user/scratch-space.git",
		}, {
			name: "job token has already been removed",
			s:    "http://gitlab-ci-token@gitlab.example.com/user/scratch-space.git",
			want: "http://gitlab.example.com/user/scratch-space.git",
		}, {
			name: "unknown url w/creds encountered",
			s:    "http://bot:test@gitlab.example.com/user/scratch-space.git",
			want: "http://bot:test@gitlab.example.com/user/scratch-space.git",
		}, {
			name: "missing schema",
			s:    "gitlab-ci-token:ciJobToken@gitlab.example.com/user/scratch-space.git",
			want: "gitlab.example.com/user/scratch-space.git",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := gitRemoveToken(tt.s); got != tt.want {
				t.Errorf("gitRemoveToken() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_artifactsExportToken(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{
			name: "artifact-uploader command, token provided",
			s:    `$\'gitlab-runner\' "artifacts-uploader" "--url" "https://gitlab.example.com/" "--token" "ciJobToken" "--id" "12"`,
			want: `$\'gitlab-runner\' "artifacts-uploader" "--url" "https://gitlab.example.com/" "--id" "12"`,
		}, {
			name: "artifact-downloader command, token provided",
			s:    `$\'gitlab-runner\' "artifacts-downloader" "--token" "ciJobToken"`,
			want: `$\'gitlab-runner\' "artifacts-downloader"`,
		}, {
			name: "artifact-uploader command, no token provided",
			s:    `$\'gitlab-runner\' "artifacts-uploader" "--url" "https://gitlab.example.com/" "--id" "12"`,
			want: `$\'gitlab-runner\' "artifacts-uploader" "--url" "https://gitlab.example.com/" "--id" "12"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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

func TestCleanupGitAskpass(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	t.Run("no builds directory defined (lacking state)", func(t *testing.T) {
		// Nothing should occur...
		CleanupGitAskpass(envparser.ExecutorEnv{}, nil, configure.General{})
	})
	t.Run("file cannot be removed", func(t *testing.T) {
		// Nothing should occur...
		CleanupGitAskpass(envparser.ExecutorEnv{}, nil, configure.General{})
	})
	t.Run("file removed, GIT_TRACE", func(t *testing.T) {
		folder := t.TempDir()
		env := envparser.ExecutorEnv{
			StatefulEnv: envparser.StatefulEnv{
				BuildsDir: folder,
			},
			RequiredEnv: envparser.RequiredEnv{
				JobToken: "T0k3n",
			},
		}

		err := CreateGitAskpass(env, nil, configure.General{})
		if err != nil {
			assert.NoError(t, err, "error generating test files")
			return
		}

		_ = os.Setenv("CUSTOM_ENV_GIT_TRACE", "1")
		defer func() { _ = os.Unsetenv("CUSTOM_ENV_GIT_TRACE") }()

		msg := mock_logging.NewMockMessenger(ctrl)
		msg.EXPECT().Stdout("GIT_ASKPASS script removed: %s", gomock.Any())

		CleanupGitAskpass(env, msg, configure.General{})
	})
	t.Run("script augmenter disabled", func(t *testing.T) {
		// Nothing should occur...
		CleanupGitAskpass(envparser.ExecutorEnv{}, nil, configure.General{
			UnrestrictedCmdline: true,
		})
	})
}

func Test_containsAction(t *testing.T) {
	tests := map[string]struct {
		eval        []string
		expStr      string
		action      func(string) string
		assertSlice func(*testing.T, []string)
	}{
		"working example": {
			eval: []string{
				"Hello",
				"example",
			},
			expStr: `[hH]ello`,
			action: func(s string) string {
				return "World!"
			},
			assertSlice: func(t *testing.T, i []string) {
				assert.Len(t, i, 2)
				assert.Equal(t, "World!", i[0])
				assert.Equal(t, "example", i[1])
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := containsAction(tt.eval, tt.expStr, tt.action)

			if tt.assertSlice != nil {
				tt.assertSlice(t, got)
			}
		})
	}
}
