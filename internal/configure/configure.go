// Package configure maintains all related structures for the Jacamar CI configuration
// through the supplied TOML file. All interactions with the config should be accomplished
// using the supported Configurer interface (authconfg or execonfig implementations).
package configure

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/BurntSushi/toml"
)

const (
	// EnvVariable is expected in the job's environment for the stateful configuration.
	EnvVariable = "JACAMAR_CI_CONFIG_STR"
)

// Configurer implements an interface for loading and interacting with the the executor's
// configuration and subsequent Options structure.
type Configurer interface {
	// LoadFile loads the specified TOML file and decodes the contents into the Options struct.
	LoadFile(string) (Options, error)
	// LoadContents decodes the already read contents of a TOML file into the Options struct.
	LoadContents(string) (Options, error)
	// PrepareState creates an encoded TOML (string) for usage as a environment variable
	// to be provided to another process.
	PrepareState(bool) (string, error)
	// Options returns the structure of a decoded configuration.
	Options() Options
	// General return the structure of a decoded configuration.
	General() General
	// Auth return the structure of a decoded configuration.
	Auth() Auth
	// Batch return the structure of a decoded configuration.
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

	RunMechanism string `toml:"run_mechanism"` // Target mechanism for execution of all CI scripts and generated commands through the auth mechanisms.
	JacamarPath  string `toml:"jacamar_path"`  // Full path to the Jacamar application, used in constructing the command for job execution.
	SourceScript string `toml:"source_script"` // Sourced prior to launching Jacamar, if auth is enabled this will be invoked by the target CI user.
	Enabled      bool   `toml:"enabled"`       // Ensure the UID for the subsequent job is linked to the CI trigger user

	Logging Logging `toml:"logging"`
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
	SharedCacheDir bool   `toml:"shared_cache_dir"` // Cache directory is shared amongst runners in the data_dir hierarchy. Default false leads to runner short hash to be used to distinguish directory structures.
}

// Options represent all defined aspects of a potential job that are
// directly obtained through the specified configuration or command line interaction.
type Options struct {
	General General `toml:"general"`
	Batch   Batch   `toml:"batch"`
	Auth    Auth    `toml:"auth"`
}

// LoadContents decodes the string versions of the exected authconfig.Options
// structure and returns the results.
func LoadContents(contents string) (Options, error) {
	if contents == "" {
		return Options{}, fmt.Errorf("missing configuration, expected in runner environment (%s)", EnvVariable)
	}

	var cfg Options
	r := strings.NewReader(contents)
	if _, err := toml.DecodeReader(r, &cfg); err != nil {
		return Options{}, fmt.Errorf("error executing DecodeReader(), %w", err)
	}

	return cfg, nil
}

// Encode returns the TOML of the options as a string in Base64.
func Encode(opt Options) (string, error) {
	buf := new(bytes.Buffer)
	if err := toml.NewEncoder(buf).Encode(opt); err != nil {
		return "", fmt.Errorf("error executing NewEncoder(), %w", err)
	}

	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}
