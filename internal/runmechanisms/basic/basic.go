// Package basic implements a non-interfering runner interface that
// redirects all input to the underlying commander for execution.
package basic

import (
	"context"

	"gitlab.com/ecp-ci/jacamar-ci/internal/augmenter"
	"gitlab.com/ecp-ci/jacamar-ci/internal/command"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/overrides"
	"gitlab.com/ecp-ci/jacamar-ci/internal/runmechanisms/utilities"
)

type Mechanism struct {
	cmdr command.Commander
}

// NewMechanism generates a basic Runner interface that will insert
// no influence over stdin/script provided.
func NewMechanism(cmdr command.Commander) Mechanism {
	return Mechanism{
		cmdr: cmdr,
	}
}

func (m Mechanism) JobScriptOutput(script string, stdin any) error {
	return m.JobSuffixScriptOutput(script, "", stdin)
}

func (m Mechanism) JobSuffixScriptOutput(script, suffix string, stdin any) error {
	if m.cmdr.SigtermReceived() {
		// SIGTERM captured, don't launch new job scripts.
		return nil
	}

	return m.PipeOutput(utilities.PrepRun(script, stdin) + suffix)
}

func (m Mechanism) JobScriptReturn(script string, stdin any) (string, error) {
	if m.cmdr.SigtermReceived() {
		// SIGTERM captured, don't launch new job scripts.
		return "", nil
	}

	return m.ReturnOutput(utilities.PrepRun(script, stdin))
}

func (m Mechanism) PipeOutput(stdin string) error {
	return m.cmdr.PipeOutput(stdin)
}

func (m Mechanism) ReturnOutput(stdin string) (string, error) {
	return m.cmdr.ReturnOutput(stdin)
}

func (m Mechanism) FileOutput(filename, stdin string) (string, error) {
	return utilities.FileOutput(filename, stdin, m.cmdr)
}

func (m Mechanism) CommandDir(dir string) {
	m.cmdr.CommandDir(dir)
}

func (m Mechanism) SigtermReceived() bool {
	return m.cmdr.SigtermReceived()
}

func (m Mechanism) RequestContext() context.Context {
	return m.cmdr.RequestContext()
}

func (m Mechanism) TransferScript(
	path string,
	stage glstages.Stage,
	env envparser.ExecutorEnv,
	opt configure.Options,
) error {
	contents, err := augmenter.JobScript(
		path, stage, env, opt.General,
		overrides.Initialize(stage, env, opt.General),
	)
	if err != nil {
		return err
	}

	m.cmdr.AppendEnv(envparser.EstablishScriptEnv(contents, opt.Auth.MaxEnvChars))

	return nil
}

func (m Mechanism) ModifyCmd(name string, arg ...string) {
	m.cmdr.ModifyCmd(name, arg...)
}
