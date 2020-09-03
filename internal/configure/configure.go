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

// RunAs represents configartion of the RunAs (e.g. service user) auth flow.
type RunAs struct {
	Enabled          bool   `toml:"enabled"`           // Use a specified RunAs user as setuid target.
	ValidationScript string `toml:"validation_script"` // Specifies the path to a script where the RunAs user will be tested against pre-existing user groups.
	RunAsVariable    string `toml:"user_variable"`     // Defines the name of the variable the RunAs user will be passed in as from the .gitlab-ci.yml file.
}

// Federation represents configuration of the Federation auth flow.
type Federation struct {
	Enabled          bool   `toml:"enabled"`           // Use a specified Federation user as setuid target.
	ValidationScript string `toml:"validation_script"` // Specifies the path to a script where the Federation user and auth token will be validated against.
}

// Logging represents configuration of how the jacamar-auth application
// will log relevant job level information.
type Logging struct {
	Enabled bool `toml:"enabled"` // Allow for system logging of key results from the jacamar-auth application.
}

// Broker organizes configurations relating to the token broker service.
type Broker struct {
	Enabled bool   `toml:"enabled"`
	URL     string `toml:"url"`      // Target URL (e.g. broker.example.gov) for the token broker service.
	Alg     string `toml:"alg"`      // Algorithm to be used for signing the Jacamar generated JWT (e.g. RS256 or HS256).
	PEMFile string `toml:"pem_file"` // PEM file to be used for RSA algorithms. Expected that the public key is shared with broker.
	Secret  string `toml:"secret"`   // Secret for HMAC algorithms. Expected to be previously shared with the broker.
	Kid     string `toml:"kid"`      // Unique Kid required when registering with the broker.
}

// Auth represents authorization process configuration for establishing a local
// target account that is associated with the GitLab user who trigger the job.
type Auth struct {
	RunAs      RunAs      `toml:"runas"`
	Federation Federation `toml:"federation"`

	UserAllowlist  []string `toml:"user_allowlist"`   // An authoritative list of users who can execute CI jobs.
	UserBlocklist  []string `toml:"user_blocklist"`   // A list of usernames that are not allowed to run CI jobs. More authoritative than group lists, but can be overridden by UserAllowlist.
	GroupAllowlist []string `toml:"groups_allowlist"` // A list of groups that are allowed to run CI jobs. Least authoritative.
	GroupBlocklist []string `toml:"groups_blocklist"` // A list of groups that are not allowed to run CI jobs.
	ShellAllowlist []string `toml:"shell_allowlist"`  // If defined, an authoritative list of acceptable shells that are defined in the user database.

	Downscope    string `toml:"downscope"`     // Target downscoping mechanism for execution of all CI scripts and generated commands through the auth mechanisms.
	JacamarPath  string `toml:"jacamar_path"`  // Full path to the Jacamar application, used in constructing the command for job execution.
	SourceScript string `toml:"source_script"` // Sourced prior to launching Jacamar, if auth is enabled this will be invoked by the target CI user.
	MaxEnvChars  int    `toml:"max_env_chars"` // MaxEnvChars is the maximum number of characters one can have in the environment (default: 10000)
	Enabled      bool   `toml:"enabled"`       // Ensure the UID for the subsequent job is linked to the CI trigger user.

	Logging Logging `toml:"logging"`
	Broker  Broker  `toml:"broker"`
}

// Batch represents configuration related to HPC schedulers.
type Batch struct {
	ArgumentsVariable string `toml:"arguments_variable"` // Expected CI variable for user provided arguments for job submission (default: SCHEDULER_PARAMETERS).
	CommandDelay      string `toml:"command_delay"`      // Sleep time for all command line interactions with the underlying scheduler, this is a duration string (default: 30s).
	NFSTimeout        string `toml:"nfs_timeout"`        //  Largest possible delay expected from NFS for files, this is a duration string (e.g. 1m).
	SchedulerBin      string `toml:"scheduler_bin"`      // Directory path used as prefix for all jop submission commands (e.g. /usr/scheduler/bin).
}

// General represents configuration options that can apply throughout the job (from authorization
// to execution).
type General struct {
	Name           string `toml:"name"`             // Executor name, description.
	Executor       string `toml:"executor"`         // Select executor, eg. shell, cobalt, slurm, etc.
	DataDir        string `toml:"data_dir"`         // Directory where builds and cache are stored. If set to $HOME, each will be stored in the given users home directory, otherwise each will will have their own user-specific workspace below this directory.
	RetainLogs     bool   `toml:"retain_logs"`      // Retain all logs generated by the underlying system (default: false, removed upon job completion).
	CustomBuildDir bool   `toml:"custom_build_dir"` // Allow users to specify their CI_BUILDS_DIR for CI jobs, the runner will ensure unique paths and fail jobs if permissions are invalid.
}

// Options represent all defined aspects of a potential job that are
// directly obtained through the specified configuration or command line interaction.
type Options struct {
	General General `toml:"general"`
	Batch   Batch   `toml:"batch"`
	Auth    Auth    `toml:"auth"`
}
