/*
	Package arguments manages the command line subcommands and shared arguments
	for the hpc executor applications. This structure is to support the multi-application
	requirements along with some aspects of the go-args library currently being used.
*/

package arguments

// config_exec stage
type ConfigCmd struct {
	Configuration string `arg:"required" help:"Target configuration for the runner, expected full path to TOML compliant file."`
}

// prepare_exec stage
type PrepareCmd struct{}

// run_exec stage
type RunCmd struct {
	Script string `arg:"positional" help:"The path to the script that GitLab Runner creates for the Custom executor to run."`
	Stage  string `arg:"positional" help:"Name of the stage."`
}

// cleanup_exec stage
type CleanupCmd struct{}

type Arguments struct {
	Config  *ConfigCmd  `arg:"subcommand:config" help:"Execute configuration stage (config_exec)"`
	Prepare *PrepareCmd `arg:"subcommand:prepare" help:"Execute prepartion stage (prepare_exec)"`
	Run     *RunCmd     `arg:"subcommand:run" help:"Execute run stage (run_exec)"`
	Cleanup *CleanupCmd `arg:"subcommand:cleanup" help:"Execute the cleanup stage (cleanup_exec)"`
}
