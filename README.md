# Jacamar CI

[![pipeline status](https://gitlab.com/ecp-ci/jacamar-ci/badges/develop/pipeline.svg)](https://gitlab.com/ecp-ci/jacamar-ci/-/commits/develop)
[![coverage report](https://gitlab.com/ecp-ci/jacamar-ci/badges/develop/coverage.svg)](https://gitlab.com/ecp-ci/jacamar-ci/-/commits/develop)
[![Go Report Card](https://goreportcard.com/badge/gitlab.com/ecp-ci/jacamar-ci)](https://goreportcard.com/report/gitlab.com/ecp-ci/jacamar-ci)

The HPC focused CI/CD implementation for the GitLab custom executor. This is
still in activate deployment and all elements are subject to changes.

## Documentation

For advanced documentation regarding all aspects of deployment and administration of
Jacamar CI please see the [wiki](https://gitlab.com/ecp-ci/jacamar-ci/-/wikis/home).

## Installation

Installation is supported via `make` and requires available to Go versions
1.14+ (see [official instructions](https://golang.org/doc/install)).

```Console
make
make install PREFIX=/usr/local
```

Though the official GitLab Runner supports the custom executor there are several
enhancements we've made that are not available in the upstream version.
As such you will also need our forked version of the runner when using Jacamar:

```Console
git clone https://gitlab.com/ecp-ci/gitlab-runner.git
cd gitlab-runner
git checkout -b custom-executor-dev origin/custom-executor-dev
make build_simple
```

Following the above commands will create a `gitlab-runner` binary in the
`out/binaries/` directory.

## Configuration

If you've administered a GitLab Runner before, the [configuration](https://docs.gitlab.com/runner/configuration/advanced-configuration.html)
will be familiar. With Jacamar it is no different as it not only relies upon
specific management of the upstream runner but also its own configuration. Both
configuration leverage [TOML](https://github.com/toml-lang/toml).

### GitLab Runner

```TOML
[[runners]]
  name = "Custom Executor Example"
  url = "https://gitlab.example.com/"
  token = "T0k3n"
  executor = "custom"
  [runners.custom]
    config_exec = "jacamar-auth"
    config_args = ["config", "--configuration", "/etc/gitlab-runner/custom-config.toml"]

    prepare_exec = "jacamar-auth"
    prepare_args = ["prepare"]

    run_exec = "jacamar-auth"
    run_args = ["run"]

    cleanup_exec = "jacamar-auth"
    cleanup_args = ["cleanup"]
```

### Jacamar

You will notice a Jacamar specific configuration is required
(`--configuration /etc/gitlab-runner/custom-config.toml`)
to account for a plethora of configuration options:

```TOML
[general]
executor = "slurm"
data_dir = "/ecp"

[auth]
enabled = true
run_mechanism = "setuid"
```

Please see the [configuration wiki](https://gitlab.com/ecp-ci/jacamar-ci/-/wikis/configurations)
for a complete list of advanced configuration options at your disposal.
