/*
	Package authconfig (authorization configuration) maintains all related structures for
	the executor specific configuration found in the defined TOML file. This includes options
	in the configuration that relate only to the authorization flow. Though all remianing
	elements of the configuration are also captured in this process (see the execconfig library)
	the implementation of this library is built around supporting only the admin defined auth
	process. Though we do not support sensitive data being defined in the configuration
	all options that only relate to auth are to be manage in such a way as they are not
	presented to the user. As such these should be regulated to use by the executor
	user responsible and not passed onto any validated user.
*/

package authconfig

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"

	// TODO (paulbry) find a new library that supports 0.5.0 TOML spec.
	"github.com/BurntSushi/toml"

	"gitlab.com/ecp-ci/hpc-executor/internal/execconfig"
)

// RunAs represents configartion of the RunAs (e.g. service user) auth flow.
type RunAs struct {
	Enabled          bool   `toml:"enabled"`           // Use a specified RunAs user as setuid target.
	ValidationScript string `toml:"validation_script"` // Specifies the path to a script where the RunAs user will be tested against pre-existing user groups.
	RunAsVariable    string `toml:"user_variable"`     // Defines the name of the variable the RunAs user will be passed in as from the .gitlab-ci.yml file.
}

// Auth represents authorization process configuration for establishing a local
// target account that is associated with the GitLab user who trigger the job.
type Auth struct {
	Enabled bool   `toml:"enabled"`  // Ensure the UID for the subsequent job is linked to the CI trigger user
	DataDir string `toml:"data_dir"` // Directory where builds and cache are stored. If set to $HOME, each will be stored in the given users home directory, otherwise each will will have their own user-specific workspace below this directory.

	UserWhitelist  []string `toml:"user_whitelist"`   // An authoritative list of users who can execute CI jobs.
	UserBlacklist  []string `toml:"user_blacklist"`   // A list of usernames that are not allowed to run CI jobs. More authoritative than group lists, but can be overridden by UserWhitelist.
	GroupWhitelist []string `toml:"groups_whitelist"` // A list of groups that are allowed to run CI jobs. Least authoritative
	GroupBlacklist []string `toml:"groups_blacklist"` // A list of groups that are not allowed to run CI jobs.
	ShellWhitelist []string `toml:"shell_whitelist"`  // If defined, an authoritative list of acceptable shells that are defined in the user database.

	RunAs RunAs `toml:"runas"`
}

// Options represent all defined aspects of a potential job that are
// directly obtained through the specified configuration or command line interaction.
type Options struct {
	General execconfig.General `toml:"general"`
	Batch   execconfig.Batch   `toml:"batch"`
	Auth    Auth               `toml:"auth"`
}

// LoadContents decodes the string versions of the exected authconfig.Options
// structure and returns the results.
func LoadContents(contents string) (Options, error) {
	if contents == "" {
		return Options{}, fmt.Errorf("missing configuration contents")
	}

	var cfg Options
	r := strings.NewReader(contents)
	if _, err := toml.DecodeReader(r, &cfg); err != nil {
		return Options{}, err
	}

	return cfg, nil
}

// LoadFile accepts a target configuration file, verifies acceptable permission
// structure, and returns the decoded configuration Options structure.
func LoadFile(file string) (Options, error) {
	if err := verifyPermissions(file); err != nil {
		return Options{}, err
	}

	r, err := ioutil.ReadFile(filepath.Clean(file))
	if err != nil {
		return Options{}, err
	}

	return LoadContents(string(r))
}

// verifyPermissions checks that the file exists and no public access has been granted.
func verifyPermissions(file string) error {
	info, err := os.Stat(file)
	if err != nil {
		return err
	}

	perm := info.Mode().String()
	if !strings.HasSuffix(perm, "---") {
		return fmt.Errorf("invalid permissions (%s) detected on %s ", perm, file)
	}

	return nil
}

// CreateExecOptions aligns acceptable values from the authorization
// options with those required at the execution layer.
func (o Options) CreateExecOptions() execconfig.Options {
	return execconfig.Options{
		General: o.General,
		Batch:   o.Batch,
	}
}

// GenerateExecContents returns a valid execconfig.Options structure encoded
// as a string.
func (o Options) GenerateExecContents() (string, error) {
	execOpt := o.CreateExecOptions()

	buf := new(bytes.Buffer)
	if err := toml.NewEncoder(buf).Encode(execOpt); err != nil {
		return "", err
	}

	return buf.String(), nil
}
