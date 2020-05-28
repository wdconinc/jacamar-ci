package main

import (
	"github.com/alexflint/go-arg"
	grmon "github.com/bcicen/grmon/agent"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/cmd/jacamar"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logger"
	"gitlab.com/ecp-ci/jacamar-ci/internal/version"
)

type args struct {
	Config  *arguments.ConfigCmd  `arg:"subcommand:config" help:"Execute configuration stage (config_exec)"`
	Prepare *arguments.PrepareCmd `arg:"subcommand:prepare" help:"Execute prepartion stage (prepare_exec)"`
	Run     *arguments.RunCmd     `arg:"subcommand:run" help:"Execute run stage (run_exec)"`
	Cleanup *arguments.CleanupCmd `arg:"subcommand:cleanup" help:"Execute the cleanup stage (cleanup_exec)"`
	Grmon   bool                  `help:"Enable goroutine command line debugging with grmon (https://github.com/bcicen/grmon), for debugging purposes only."`
}

func (args) Version() string {
	return version.Obtain()
}

func main() {
	var op args
	arg.MustParse(&op)

	if op.Grmon { // TODO (paulbry) remove dev/debug feature
		logger.Warn("Monitoring for goroutines enabled for debugging, please disable if in a production environment.")
		grmon.Start()
	}

	cmdJacamar := jacamar.ConcreteArgs{
		Config:  op.Config,
		Prepare: op.Prepare,
		Run:     op.Run,
		Cleanup: op.Cleanup,
	}
	cmdJacamar.Start()
}
