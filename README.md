# Jacamar CI

[![pipeline status](https://gitlab.com/ecp-ci/jacamar-ci/badges/develop/pipeline.svg)](https://gitlab.com/ecp-ci/jacamar-ci/-/commits/develop)
[![coverage report](https://gitlab.com/ecp-ci/jacamar-ci/badges/develop/coverage.svg)](https://gitlab.com/ecp-ci/jacamar-ci/-/commits/develop)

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

Though the upstream runner support the custom executor there are several
changes we've made to the GitLab Runner not available in the upstream version.
As such you will need ot create

```Console
git clone https://gitlab.com/ecp-ci/gitlab-runner.git
cd gitlab-runner
git checkout -b custom-executor-stable origin/custom-executor-stable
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

You will notice a Jacamar specific configuration is required to account for a
plethora of configuration options:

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
