// Package authconfig (authorization configuration) maintains the implementation of
// the configure.Configurer interface specifically for the jacamar-ci-auth appplication.
//
// Though we do not support sensitive data being defined in the configuration,
// all options that only relate to auth are to be manage in such a way as they are not
// presented to the user during standard job workflows.
package authconfig

import (
	"encoding/base64"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
)

// Config maintains all identified options applicable to the running job.
type Config struct {
	opt configure.Options
}

// LoadFile ensures that the specific file cannot be influenced through
// invalid public permissions before reading and decoding the contents.
func (c Config) LoadFile(file string) (configure.Options, error) {
	if err := verifyPermissions(file); err != nil {
		return configure.Options{}, err
	}

	r, err := ioutil.ReadFile(filepath.Clean(file))
	if err != nil {
		return configure.Options{}, fmt.Errorf("error executing ReadFile(), %w", err)
	}

	return c.LoadContents(string(r))
}

// LoadContents decodes the contents of a TOML file.
func (c Config) LoadContents(contents string) (configure.Options, error) {
	return configure.LoadContents(contents)
}

// PrepareState creates an encoded TOML (string) for usage as
// a environmental variable provided to another process. Indicate
// if configuration should be downscoped prior to encoding.
func (c Config) PrepareState(scope bool) (string, error) {
	if scope {
		c.opt = configure.Options{
			General: c.opt.General,
			Batch:   c.opt.Batch,
		}
	}
	return configure.Encode(c.opt)
}

// Options returns the contents of a validated/decoded configuration.
func (c Config) Options() configure.Options {
	return c.opt
}

// General return the structure of a decoded configuration.
func (c Config) General() configure.General {
	return c.opt.General
}

// Auth return the structure of a decoded configuration.
func (c Config) Auth() configure.Auth {
	return c.opt.Auth
}

// Batch return the structure of a decoded configuration.
func (c Config) Batch() configure.Batch {
	return c.opt.Batch
}

// verifyPermissions checks that the file exists and no public access has been granted.
// This is an exception for managing the configuration at the authorization layer.
func verifyPermissions(file string) error {
	info, err := os.Stat(file)
	if err != nil {
		return fmt.Errorf("unable to identify file (%s), %w", file, err)
	}

	perm := info.Mode().String()
	if !strings.HasSuffix(perm, "---") {
		return fmt.Errorf("invalid permissions (%s) detected on configuration %s ", perm, file)
	}

	return nil
}

// NewAuthConfig accepts a target configuration, either a complete file path
// or the configure.EnvVariable. The appropriate contents of the associated
// target will be loaded and made available through the returned interface.
func NewAuthConfig(tar string) (cfg Config, err error) {
	if tar == configure.EnvVariable {
		encoded := os.Getenv(configure.EnvVariable)
		var decoded []byte
		decoded, err = base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			return Config{}, fmt.Errorf("error executing DecodeString() on %s contents, %w", configure.EnvVariable, err)
		}
		cfg.opt, err = cfg.LoadContents(string(decoded))
	} else {
		cfg.opt, err = cfg.LoadFile(tar)
	}
	defaults(&cfg)

	return
}

func defaults(cfg *Config) {
	if cfg.opt.Auth.MaxEnvChars == 0 {
		cfg.opt.Auth.MaxEnvChars = 10000
	}
}
