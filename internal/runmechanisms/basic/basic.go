// Package basic implements a non-interfering runner interface that
// redirects all input to the underlying commander for execution.
package basic

import (
	"fmt"
	"net/url"
	"os"
	"reflect"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/augmenter"
	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

type mechanism struct {
	cmdr      command.Commander
	buildsDir string
	cacheDir  string
}

func (m *mechanism) JobScriptOutput(script string, stdin ...interface{}) error {
	return m.PipeOutput(m.prepStdin(script, stdin...))
}

func (m *mechanism) JobScriptReturn(script string, stdin ...interface{}) (string, error) {
	return m.ReturnOutput(m.prepStdin(script, stdin...))
}

func (m *mechanism) prepStdin(script string, stdin ...interface{}) string {
	var sb strings.Builder

	r := reflect.ValueOf(stdin)
	if !r.IsZero() {
		sb.WriteString(fmt.Sprint(stdin...))
		sb.WriteString(" ")
	}

	sb.WriteString(script)

	return sb.String()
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

func (m *mechanism) TransferScript(
	path string,
	stage string,
	env envparser.ExecutorEnv,
	cfg configure.Auth,
) error {
	rules := augmenter.Rules{
		UnrestrictedCmdline:  false,
		AllowUserCredentials: false,
		RedactedEnvVars: []string{
			"GITLAB_AUTH_TOKEN",
			// The CI_JOB_JWT is not used at this time so we are going
			// to simply redact it for the time being.
			"CI_JOB_JWT",
		},
	}

	if cfg.Broker.URL != "" {
		rules.TrustedJobToken = os.Getenv("TRUSTED_CI_JOB_TOKEN")
		rules.TargetJobToken = env.StatefulEnv.BrokerToken
		rules.TrustedURL = urlScheme(env.RequiredEnv.ServerURL)
		rules.TargetURL = urlScheme(cfg.Broker.URL)
	}

	contents, err := rules.JobScript(path, stage, env.StatefulEnv.BuildsDir)
	if err != nil {
		return err
	}

	m.cmdr.AppendEnv(envparser.EstablishScriptEnv(contents, cfg.MaxEnvChars))

	return nil
}

func urlScheme(s string) string {
	u, _ := url.Parse(s)
	return u.Host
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
