// Package basic implements a non-interfering runner interface that
// redirects all input to the undering commander for execution.
package basic

import (
	"fmt"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/augmenter"
	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

type mechanism struct {
	cmdr      command.Commander
	buildsDir string
	cacheDir  string
}

func (m *mechanism) JobScriptOutput(script string, stdin ...interface{}) error {
	return m.PipeOutput(strings.TrimSpace(fmt.Sprint(stdin...) + " " + script))
}

func (m *mechanism) JobScriptReturn(script string, stdin ...interface{}) (string, error) {
	return m.ReturnOutput(strings.TrimSpace(fmt.Sprint(stdin...) + " " + script))
}

func (m *mechanism) PipeOutput(stdin string) error {
	return m.cmdr.PipeOutput(stdin)
}

func (m *mechanism) ReturnOutput(stdin string) (string, error) {
	return m.cmdr.ReturnOutput(stdin)
}

func (m *mechanism) CommandDir(dir string) {
	m.cmdr.CommandDir(dir)
}

func (m *mechanism) SigtermReceived() bool {
	return m.cmdr.SigtermReceived()
}

func (m *mechanism) BuildsDir() string {
	return m.buildsDir
}

func (m *mechanism) CacheDir() string {
	return m.cacheDir
}

func (m *mechanism) TransferScript(path, stage, projectDir string, maxEnvChars int) error {
	rules := augmenter.Rules{
		UnrestrictedCmdline:  false,
		AllowUserCredentials: false,
		RedactedEnvVars: []string{
			"GITLAB_AUTH_TOKEN",
			"CI_JOB_JWT",
		},
	}

	contents, err := rules.JobScript(path, stage, projectDir)
	if err != nil {
		return err
	}

	m.cmdr.AppendEnv(envparser.EstablishScriptEnv(contents, maxEnvChars))

	return nil
}

// NewMechanism generates a basic Runner interface that will insert
// no influence over stdin/script provided.
func NewMechanism(cmdr command.Commander, auth authuser.Authorized) *mechanism {
	return &mechanism{
		cmdr:      cmdr,
		buildsDir: auth.BuildsDir(),
		cacheDir:  auth.CacheDir(),
	}
}
