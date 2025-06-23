package overrides

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
)

func Test_ssh(t *testing.T) {
	t.Run("no target", func(t *testing.T) {
		assert.Len(t, sshInit(cfg{}, []Overrider{}), 0)
	})

	t.Run("no target", func(t *testing.T) {
		t.Setenv(envkeys.UserEnvPrefix+envkeys.FFGitSSHOverride, "test-gitlab.example.com:42")

		assert.Len(t, sshInit(cfg{
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					ServerURL: "https://gitlab.example.com",
				},
			},
		}, []Overrider{}), 1)
	})

	gitStage := ssh{
		serverURL: "https://gitlab.example.com",
		stage:     glstages.GetSources,
		sshTar:    "test-gitlab.example.com:42",
	}

	afterStage := ssh{
		serverURL: "https://gitlab.example.com",
		stage:     glstages.AfterScript,
		sshTar:    "test-gitlab.example.com:42",
	}

	t.Run("ScriptPreAppend", func(t *testing.T) {
		t.Setenv(envkeys.UserEnvPrefix+envkeys.CIProjectDir, t.TempDir())

		assert.Empty(t, afterStage.ScriptPreAppend())
		assert.Len(t, gitStage.ScriptPreAppend(), 1)
	})

	t.Run("generic behavior", func(t *testing.T) {
		assert.Empty(t, gitStage.ModifyEval(""))
		gitStage.PreRunExec()
	})

}

func Test_sshTarGet(t *testing.T) {
	tests := map[string]struct {
		tarEnv    map[string]string
		wantVal   string
		wantFound bool
	}{
		"hostname and standard port": {
			tarEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.FFGitSSHOverride: "1",
				envkeys.UserEnvPrefix + envkeys.CISSHHost:        "gitlab.example.com",
				envkeys.UserEnvPrefix + envkeys.CISSHPort:        "22",
			},
			wantVal:   "git@gitlab.example.com:",
			wantFound: true,
		},
		"hostname and non-standard port": {
			tarEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.FFGitSSHOverride: "1",
				envkeys.UserEnvPrefix + envkeys.CISSHHost:        "gitlab.example.com",
				envkeys.UserEnvPrefix + envkeys.CISSHPort:        "9001",
			},
			wantVal:   "git@gitlab.example.com:9001",
			wantFound: true,
		},
		"user defined": {
			tarEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.FFGitSSHOverride: "example@test-gitlab.example.com:42",
				envkeys.UserEnvPrefix + envkeys.CISSHHost:        "gitlab.example.com",
				envkeys.UserEnvPrefix + envkeys.CISSHPort:        "22",
			},
			wantVal:   "example@test-gitlab.example.com:42",
			wantFound: true,
		},
		"override": {
			tarEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.FFGitSSHOverride: "test-gitlab.example.com:42",
				envkeys.UserEnvPrefix + envkeys.CISSHHost:        "gitlab.example.com",
				envkeys.UserEnvPrefix + envkeys.CISSHPort:        "22",
			},
			wantVal:   "git@test-gitlab.example.com:42",
			wantFound: true,
		},
		"not defined": {
			tarEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.CISSHHost: "gitlab.example.com",
				envkeys.UserEnvPrefix + envkeys.CISSHPort: "22",
			},
			wantVal:   "",
			wantFound: false,
		},
		"short": {
			tarEnv: map[string]string{
				envkeys.UserEnvPrefix + envkeys.FFGitSSHOverride: ".com",
				envkeys.UserEnvPrefix + envkeys.CISSHHost:        "gitlab.example.com",
				envkeys.UserEnvPrefix + envkeys.CISSHPort:        "22",
			},
			wantVal:   "",
			wantFound: false,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			for k, v := range tt.tarEnv {
				t.Setenv(k, v)
			}

			gotVal, gotFound := sshTarGet()
			if gotVal != tt.wantVal {
				t.Errorf("sshTarGet() got = %v, want %v", gotVal, tt.wantVal)
			}
			if gotFound != tt.wantFound {
				t.Errorf("sshTarGet() got1 = %v, want %v", gotFound, tt.wantFound)
			}
		})
	}
}
