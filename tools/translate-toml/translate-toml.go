package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logger"
)

type cacheConfig struct {
	Shared bool `toml:"Shared"`
}

type customBuildDir struct {
	Enabled bool `toml:"enabled"`
}

type runnerSettings struct {
	Executor string `toml:"executor"`

	CustomBuildDir *customBuildDir `toml:"custom_build_dir"`
	Cache          *cacheConfig    `toml:"cache"`
}

type runnerConfig struct {
	Name string `toml:"name"`

	Federated    bool   `toml:"federated"`
	ValidateAuth string `toml:"validate_auth"`

	SetUID               bool     `toml:"setuid"`
	SetUIDDataDir        string   `toml:"setuid_data_dir"`
	SetUIDUserWhitelist  []string `toml:"setuid_user_whitelist"`
	SetUIDUserBlacklist  []string `toml:"setuid_user_blacklist"`
	SetUIDGroupWhitelist []string `toml:"setuid_groups_whitelist"`
	SetUIDGroupBlacklist []string `toml:"setuid_groups_blacklist"`
	SetUIDRunAs          bool     `toml:"setuid_allow_run_as"`
	SetUIDValidateRunAs  string   `toml:"setuid_validate_run_as"`
	SetUIDRunAsUser      string   `toml:"setuid_run_as_user"`

	BatchSystem              string `toml:"batch_system"`
	BatchRequiredSpecs       string `toml:"batch_required_args"`
	BatchSchedulerParameters string `toml:"batch_scheduler_parameters"`
	RetainSchedulerLogs      bool   `toml:"retain_scheduler_logs"`
	SchedAccountingLogs      string `toml:"scheduler_accounting_logs"`
	NFSTimeout               string `toml:"nfs_timeout"`
	SchedulerBin             string `toml:"scheduler_bin"`

	ShellWhitelist   []string `toml:"shell_whitelist"`
	HideSensitiveEnv bool     `toml:"hide_sensitive_env"`

	runnerSettings
}

type gitlabCfg struct {
	LogLevel  *string         `toml:"log_level"`
	LogFormat *string         `toml:"log_format"`
	Runners   []*runnerConfig `toml:"runners" json:"runners"`
}

func loadGitLabCfg(file string) (gitlabCfg, error) {
	r, err := ioutil.ReadFile(filepath.Clean(file))
	if err != nil {
		return gitlabCfg{}, err
	}

	var glCfg gitlabCfg
	nr := strings.NewReader(string(r))
	if _, err := toml.DecodeReader(nr, &glCfg); err != nil {
		return gitlabCfg{}, err
	}
	return glCfg, nil
}

func generateJacamarCfg(cur runnerConfig) (configure.Options, error) {
	var opt configure.Options

	opt.General.Name = cur.Name

	// handle executor
	executor := strings.ToLower(cur.Executor)
	if executor == "batch" || executor == "shell" {
		opt.General.Executor = executor
		if executor == "batch" {
			if cur.BatchSystem != "" {
				opt.General.Executor = strings.ToLower(cur.BatchSystem)
			} else {
				opt.General.Executor = "cobalt || lsf || slurm"
				logger.Warn("Unable to identify specific batch system for executor, please address manually ([genera].executor)")
			}
			opt.Batch.ArgumentsVariable = cur.BatchSchedulerParameters
			opt.Batch.NFSTimeout = cur.NFSTimeout
			opt.Batch.SchedulerBin = cur.SchedulerBin
			opt.General.RetainLogs = cur.RetainSchedulerLogs

			if cur.BatchRequiredSpecs != "" {
				logger.Warn("BatchRequiredSpecs is not currently supported by Jacamar, please notify developers if this is required.")
			}
		}
	} else {
		return opt, errors.New("invalid executor detected in configuration, must be either shell or batch executor")
	}

	// handle data_dir
	opt.General.DataDir = cur.SetUIDDataDir
	if opt.General.DataDir == "" {
		logger.Warn("A data directory must be specified in order for Jacamar CI to function, please address manually ([genera].data_dir)")
	}

	// setuid
	// Note, though not required now, setuid used to be needed before
	// any "authorization" like processes would take place.
	if cur.SetUID {
		opt.Auth.Enabled = true
		opt.Auth.RunMechanism = "setuid"

		// runas
		opt.Auth.RunAs.Enabled = cur.SetUIDRunAs
		opt.Auth.RunAs.ValidationScript = cur.SetUIDValidateRunAs
		opt.Auth.RunAs.RunAsVariable = cur.SetUIDRunAsUser

		// federation
		opt.Auth.Federation.Enabled = cur.Federated
		opt.Auth.Federation.ValidationScript = cur.ValidateAuth

		// lists
		opt.Auth.GroupBlocklist = cur.SetUIDGroupBlacklist
		opt.Auth.GroupAllowlist = cur.SetUIDGroupWhitelist
		opt.Auth.UserBlocklist = cur.SetUIDUserBlacklist
		opt.Auth.UserAllowlist = cur.SetUIDUserWhitelist
		opt.Auth.ShellAllowlist = cur.ShellWhitelist
	}

	// misc
	if cur.CustomBuildDir != nil {
		opt.General.CustomBuildDir = cur.CustomBuildDir.Enabled
	}
	if cur.Cache != nil {
		opt.General.SharedCacheDir = cur.Cache.Shared
	}

	return opt, nil
}

func createFile(cfg configure.Options) (string, error) {
	path, err := os.Getwd()
	if err != nil {
		return "", err
	}

	file, err := ioutil.TempFile(path, "jacamar-config-*.toml")
	if err != nil {
		return "", err
	}

	buf := new(bytes.Buffer)
	if err := toml.NewEncoder(buf).Encode(cfg); err != nil {
		return "", err
	}

	_, err = file.Write(buf.Bytes())
	if err != nil {
		return "", err
	}

	return file.Name(), nil
}

func main() {
	flag.Parse()
	if flag.NArg() != 1 {
		logger.Error("Missing required source toml file excepted as argument (e.g. /etc/gitlab-runner/config.toml)")
		os.Exit(1)
	}

	glCfg, err := loadGitLabCfg(flag.Arg(0))
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	logger.Notify("\nCurrently configured runners\n")
	for i, r := range glCfg.Runners {
		fmt.Println(fmt.Sprintf("%d - %s", i, r.Name))
	}

	fmt.Print("Select index of runner: ")
	var in int
	_, err = fmt.Scanf("%d", &in)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	logger.Notify("\nBeginning translation process...")
	jacamarCfg, err := generateJacamarCfg(*glCfg.Runners[in])
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	logger.Notify("Process completed\n")

	fileName, err := createFile(jacamarCfg)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	logger.Notify("Configuration file created: " + fileName)
}
