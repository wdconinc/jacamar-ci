package main

import (
	"github.com/alexflint/go-arg"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/cmd/jacamar"
	"gitlab.com/ecp-ci/jacamar-ci/internal/version"
)

type args struct {
	Config    *arguments.ConfigCmd    `arg:"subcommand:config" help:"Execute configuration stage (config_exec)"`
	Prepare   *arguments.PrepareCmd   `arg:"subcommand:prepare" help:"Execute preparation stage (prepare_exec)"`
	Run       *arguments.RunCmd       `arg:"subcommand:run" help:"Execute run stage (run_exec)"`
	Cleanup   *arguments.CleanupCmd   `arg:"subcommand:cleanup" help:"Execute the cleanup stage (cleanup_exec)"`
	Translate *arguments.TranslateCmd `arg:"subcommand:translate" help:"Translate a configuration TOML file previously used with the Runner fork to that of a supported Jacamar configuration."`
	Register  *arguments.RegisterCmd  `arg:"subcommand:register" help:"Interactive registration for both the GitLab-Runner as well as Jacamar CI."`
}

func (args) Version() string {
	return version.Obtain()
}

func main() {
	var op args
	arg.MustParse(&op)

	jacamar.Start(arguments.ConcreteArgs{
		Config:    op.Config,
		Prepare:   op.Prepare,
		Run:       op.Run,
		Cleanup:   op.Cleanup,
		Translate: op.Translate,
		Register:  op.Register,
	})
}
