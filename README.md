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
As such you will also need to build and install a patched version of the runner.
To best support this process we've created a local
[Spack](https://spack.io/) repository.

```Console
$ spack repo add $(pwd)/build/package/Spack/jacamar-repo
==> Added repo with namespace 'jacamar-repo'.
$ spack install gitlab-runner@13.2.1+jacamar+federation
...
$ spack load gitlab-runner@13.2.1+jacamar+federation
$ gitlab-runner --version
Version:      13.2.1
Git revision: unknown
Git branch:
GO version:   go1.14.6
Built:        2020-08-20T22:03:18+0000
OS/Arch:      linux/amd64
```

Following the above commands will create a `gitlab-runner` package you can use
for testing. Remember in our case the version of the runner only matters
in regards to the `gitlab-runner run` command.

Please note that once Jacamar is ready for production we aim to have an even more
minimally influenced runner released along side. At this moment we do not
advise using Jacamar in production as there is still more testing/acceptance
that is required.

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
downscope = "setuid"
```

Please see the [configuration wiki](https://gitlab.com/ecp-ci/jacamar-ci/-/wikis/configurations)
for a complete list of advanced configuration options at your disposal.
