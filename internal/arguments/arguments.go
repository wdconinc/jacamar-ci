// Package arguments manages the command line subcommands and shared arguments
// for the Jacamar CI applications. This structure is to support the multi-application
// requirements along with some aspects of the go-args library currently being used.
package arguments

// ConfigCmd define the arguments for config_exec stage.
type ConfigCmd struct {
	Configuration string `arg:"required" help:"Target configuration for the runner, expected full path to TOML compliant file."`
}

// PrepareCmd defines the arguments for the prepare_exec stage.
type PrepareCmd struct{}

// RunCmd defines the arguments for the run_exec stage.
type RunCmd struct {
	Script string `arg:"positional" help:"The path to the script that GitLab Runner creates for the Custom executor to run."`
	Stage  string `arg:"positional" help:"Name of the stage."`
}

// CleanupCmd defines the arguments for the cleanup_exec stage.
type CleanupCmd struct {
	Configuration string `arg:"" help:"Target configuration for the runner, expected full path to TOML compliant file. Resupplying to cleanup can assist in better identifying error messages that may have lead to early failures in the config stage."`
}

// ConcreteArgs organizes all supported subcommands.
type ConcreteArgs struct {
	Config  *ConfigCmd
	Prepare *PrepareCmd
	Run     *RunCmd
	Cleanup *CleanupCmd
}
