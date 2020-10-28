// Package configure maintains all related structures for the Jacamar CI configuration
// through the supplied TOML file. All interactions with the config should be accomplished
// using the supported Configurer interface.
package configure

const (
	// EnvVariable is expected in the job's environment for the stateful configuration.
	EnvVariable = "JACAMAR_CI_CONFIG_STR"
)

// Configurer implements an interface for loading and interacting with the the executor's
// configuration and subsequent Options structure.
type Configurer interface {
	PrepareState(bool) (string, error)
	Options() Options
	General() General
	Auth() Auth
	Batch() Batch
}

// RunAs represents configuration of the RunAs (e.g. service user) to affect
// or validate the user context in the auth flow.
type RunAs struct {
	// ValidationScript the path to a script where the RunAs user will be tested against
	// pre-existing user groups.
	ValidationScript string `toml:"validation_script"`
	// SHA256 sum of plugin/script, if provided will be checked.
	SHA256 string `toml:"sha256"`
	// RunAsVariable defines the name of the variable the RunAs user will be passed in as
	// from the .gitlab-ci.yml file.
	RunAsVariable string `toml:"user_variable"`
}

// Federation represents configuration of the Federation auth flow.
type Federation struct {
	// ValidationScript the path to a script where the Federation user and auth token
	// will be validated against.
	ValidationScript string `toml:"validation_script"`
}

// Logging represents configuration of how the jacamar-auth application
// will log relevant job level information.
type Logging struct {
	// Enabled allows for system logging of key results from the jacamar-auth application.
	Enabled bool `toml:"enabled"`
}

// Broker organizes configurations relating to the token broker service.
type Broker struct {
	// URL (e.g. broker.example.gov) for the token broker service. Required to use the broker.
	URL string `toml:"url"`
	// Alg (algorithm) to be used for signing the Jacamar generated JWT (e.g. RS256 or HS256).
	Alg string `toml:"alg"`
	// PEMFile to be used for RSA algorithms. Expected that the public key is shared with broker.
	PEMFile string `toml:"pem_file"`
	// Kid required when registering with the broker. Must be unique.
	Kid string `toml:"kid"`
}

// Auth represents authorization process configuration for establishing a local
// target account that is associated with the GitLab user who trigger the job.
type Auth struct {
	RunAs      RunAs      `toml:"runas"`
	Federation Federation `toml:"federation"`

	// UserAllowlist is an authoritative list of users who can execute CI jobs.
	UserAllowlist []string `toml:"user_allowlist"`
	// UserBlocklist is a list of usernames that are not allowed to run CI jobs. More
	// authoritative than group lists, but can be overridden by UserAllowlist.
	UserBlocklist []string `toml:"user_blocklist"`
	// GroupAllowlist is a list of groups that are allowed to run CI jobs. Least authoritative.
	GroupAllowlist []string `toml:"groups_allowlist"`
	// GroupBlocklist is a list of groups that are not allowed to run CI jobs.
	GroupBlocklist []string `toml:"groups_blocklist"`
	// ShellAllowlist is an authoritative list of acceptable shells that are defined in the
	// user database.
	ShellAllowlist []string `toml:"shell_allowlist"`

	// Downscope target mechanism for execution of all CI scripts and generated
	// commands through the auth mechanisms (e.g. setuid).
	Downscope string `toml:"downscope"`
	// JacamarPath full path to the Jacamar application, used in constructing the
	// command for job execution.
	JacamarPath string `toml:"jacamar_path"`
	// SourceScript prior to launching Jacamar, will be invoked by the target CI user.
	SourceScript string `toml:"source_script"`
	// MaxEnvChars is the maximum number of characters one can have in the environment
	// (default: 10000)
	MaxEnvChars int `toml:"max_env_chars"`

	Logging Logging `toml:"logging"`
	Broker  Broker  `toml:"broker"`
}

// Batch represents configuration related to HPC schedulers.
type Batch struct {
	// ArgumentsVariable potential CI variables for user provided arguments for job submission
	// (default (always enforced): SCHEDULER_PARAMETERS).
	ArgumentsVariable []string `toml:"arguments_variable"`
	// CommandDelay is the sleep time for all command line interactions with the underlying
	// scheduler, this is a duration string (default: 30s).
	CommandDelay string `toml:"command_delay"`
	// NFSTimeout si the largest possible delay expected from NFS for files, this is a
	// duration string (e.g. 1m).
	NFSTimeout string `toml:"nfs_timeout"`
	// SchedulerBin a directory path used as prefix for all jop submission commands
	// (e.g. /usr/scheduler/bin).
	SchedulerBin string `toml:"scheduler_bin"`
}

// General represents configuration options that can apply throughout the job (from authorization
// to execution).
type General struct {
	// Name option description, associated with config in system logs.
	Name string `toml:"name"`
	// Executor type, eg. shell, cobalt, slurm, etc.
	Executor string `toml:"executor"`
	// DataDir a directory where builds and cache are stored. If set to $HOME, each will
	// be stored in the given users home directory, otherwise each will will have their
	// own user-specific workspace below this directory.
	DataDir string `toml:"data_dir"`
	// RetainLogs indicated all logs generated by the underlying system should be kept
	// (default: false, removed upon job completion).
	RetainLogs bool `toml:"retain_logs"`
	// CustomBuildDir allow users to specify their CI_BUILDS_DIR for CI jobs, the runner will
	// ensure unique paths and fail jobs if permissions are invalid.
	CustomBuildDir bool `toml:"custom_build_dir"`
}

// Options represent all defined aspects of a potential job that are
// directly obtained through the specified configuration or command line interaction.
type Options struct {
	General General `toml:"general"`
	Batch   Batch   `toml:"batch"`
	Auth    Auth    `toml:"auth"`
}
