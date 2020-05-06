# Jacamar CI

[![pipeline status](https://gitlab.com/ecp-ci/jacamar-ci/badges/develop/pipeline.svg)](https://gitlab.com/ecp-ci/jacamar-ci/-/commits/develop) [![coverage report](https://gitlab.com/ecp-ci/jacamar-ci/badges/develop/coverage.svg)](https://gitlab.com/ecp-ci/jacamar-ci/-/commits/develop)

The HPC focused CI/CD implementation for the GitLab custom executor. This is
still in activate deployment and all elements are subject to changes.

## Installation

Installation is supported via `make` and requires available to Go versions
1.14+ (see [official instructions](https://golang.org/doc/install)).

```Console
make
make install PREFIX=/usr/local
```

Though the upstream runner support the custom executor there are several
changes we've made to the GitLab Runner not available in the upstream version.
As such you will need ot create

```Console
git clone https://gitlab.com/ecp-ci/gitlab-runner.git
cd gitlab-runner
git checkout -b custom-executor-dev origin/custom-executor-dev
make build_simple
```

Following the above command will create a `gitlab-runner` binary in the
`out/binaries/` directory. For testing purposes this may be easier to manage.
However, it is possible to also create a GitLab Runner RPM by instead using the
`make package-rpm-hpc TARGET=x86_64` command. This will leverage the
[RPMBUID](https://rpm-packaging-guide.github.io/) process. Upon completion
the RPM can be found under the `out/rpm/` directory.

## Configuration

If you've administered a GitLab Runner before [configuration](https://docs.gitlab.com/runner/configuration/advanced-configuration.html)
may be a familiar topic. With Jacamar it is no different as it not only relies upon
specific management of the upstream runner but also its own configuration. Both
configuration leverage [TOML](https://github.com/toml-lang/toml).

### GitLab Runner

```TOML
[[runners]]
  name = "Custom Executor Test"
  url = "https://gitlab.example.com/"
  token = "TOKEN"
  executor = "custom"
  builds_dir = "/var/tmp/ce/builds"
  cache_dir = /var/tmp/ce"/cache"
  [runners.custom_build_dir]
  [runners.cache]
    [runners.cache.s3]
    [runners.cache.gcs]
  [runners.custom]
    config_exec = "jacamar-auth"
    config_args = ["config", "--configuration", "/etc/gitlab-runner/custom-config.toml"]

    prepare_exec = "jacamar-auth"
    prepare_args = ["prepare"]

    run_exec = "jacamar-auth"
    run_args = ["run"]

    cleanup_exec = "jacamar-auth"
    cleanup_args = ["cleanup", "--configuration", "/etc/gitlab-runner/custom-config.toml"]
```

Depending on your deployment the above example configuration (normally found at
`/etc/gitlab-runner/config.toml`). There are several aspects of the configuration
that are required.

* The `builds_dir` and `cache_dir` are currently required by the GitLab Runner though we override
  these are part of the authorization process. We will work on a fix for this.
* `executor` must be set to `"custom"`
* The custom executor's settings, `[runners.custom]`, should be configured to use the `jacamar-auth`
  application for all execution stages.
* The arguments passed to each stage should follow the above as well, we leverage sub-commands
  for the applications command line arguments. Though not for the `config_args` you will also
  need to specific the `--configuration` which will point to the Jacamar specific configuration
  file detailed below.
* Re-declaring the  `--configuration` in `cleanup_args` is not required. However, keep in mind that all
  aspects of Jacamar rely on the contents of this file. Not specifying it will lead to deceptive
  error messages logged by the runner or failed cleanup actions. This is due to the behavior of
  the GitLab Runner that we are unable ot account for using other methods.

All Setuid / Bach executor aspects will now only be made available through
the Jacamar CI config (`--configuration`).

### HPC

```TOML
[general]
executor = "slurm" # required
name = "My Example Configuration"

[auth]
enabled = true
run_mechanism = "setuid"
data_dir = "/ecp"
user_whitelist = ["u1"]
user_blacklist = ["g1", "g2"]
groups_whitelist = ["u2"]
groups_blacklist = ["g3"]
shell_whitelist = ["/bin/bash"]

    [auth.runas]
    enabled = true
    validation_script = "valid.bash"
    user_variable = "RUNAS"

[batch]
arguments_variable = "SCHEDULER_PARAMETERS"
nfs_timeout = "1m"
```

The above is a more complete configuration, not all aspects are required. Additionally
ongoing changes will work to expand the available options. Please note that the HPC
configuration cannot have public file permissions enabled, we verify that the file is
only accessible by owner/group.

* The `executor` should be set to one of the currently supported options: `shell`, `cobalt`, `lsf`,
  `slurm`.
* The `run_mechanism` is responsible for determining how commands will be executed. In the case of
  `setuid` the underlying Go syscall libraries will be used to ensure the child process is
  created and belongs to the validated user as part of the authorization process. Leaving this
  blank will cause job to execute under the current GitLab Runner user.
* The concept of "setuid" has been replaced in the configuration as `auth`. If you used to run with
  `setuid = true` then `enabled = true` should be set now. The remainder of the settings should
  align with your previously used settings.
* Federation is not enabled at this time.
* All batch executor functionality is under the `[batch]`settings.
