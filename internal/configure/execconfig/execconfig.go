// Package execconfig (authorization configuration) maintains the implementation of
// the configure.Configurer interface specifically for the jacamar-ci appplication.
package execconfig

import (
	"encoding/base64"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
)

// Config maintains all identified options applicable to the running job.
type Config struct {
	opt configure.Options
}

// LoadFile reads and decoding the contents of the specified file.
func (c Config) LoadFile(file string) (configure.Options, error) {
	r, err := ioutil.ReadFile(filepath.Clean(file))
	if err != nil {
		return configure.Options{}, fmt.Errorf("failed executing ReadFile(), %w", err)
	}

	return c.LoadContents(string(r))
}

// LoadContents decodes the contents of a TOML file.
func (c Config) LoadContents(contents string) (configure.Options, error) {
	return configure.LoadContents(contents)
}

// PrepareState creates an encoded TOML (string) for usage as
// a environment variable provided to another process. Indicate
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

// Options returns the structure of a decoded configuration.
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

// NewExecConfig accepts a target configuration, either a complete file path
// or the configure.EnvVariable. The appropriate contents of the associated
// target will be loaded and made available through the returned interface.
func NewExecConfig(tar string) (cfg Config, err error) {
	if tar == configure.EnvVariable {
		encoded := os.Getenv(configure.EnvVariable)
		var decoded []byte
		decoded, err = base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			return Config{}, fmt.Errorf("failed DecodeString() on %s contents, %w", configure.EnvVariable, err)
		}
		cfg.opt, err = cfg.LoadContents(string(decoded))
	} else {
		cfg.opt, err = cfg.LoadFile(tar)
	}
	defaults(&cfg)

	return
}

func defaults(cfg *Config) {
	if cfg.opt.Batch.NFSTimeout == "" {
		cfg.opt.Batch.NFSTimeout = "30s"
	}
}
