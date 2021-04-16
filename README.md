# Jacamar CI

[![pipeline status](https://gitlab.com/ecp-ci/jacamar-ci/badges/develop/pipeline.svg)](https://gitlab.com/ecp-ci/jacamar-ci/-/commits/develop)
[![coverage report](https://gitlab.com/ecp-ci/jacamar-ci/badges/develop/coverage.svg)](https://gitlab.com/ecp-ci/jacamar-ci/-/commits/develop)
[![Go Report Card](https://goreportcard.com/badge/gitlab.com/ecp-ci/jacamar-ci)](https://goreportcard.com/report/gitlab.com/ecp-ci/jacamar-ci)

**IMPORTANT** There are several changes in progress for the upcoming `0.6.0` release
that aim to make deployment easier and with stronger defaults. As such the changes
that exist in `develop` (especially the removal of the `jacamar-auth` application)
may not be directly observed throughout all documentation at this time.

Jacamar is the HPC focused CI/CD driver for GitLab’s
[custom executor](https://docs.gitlab.com/runner/executors/custom.html).
The core goal of this project is to establish a maintainable, yet extensively configurable
tool that will bridge the gap between GitLab’s robust testing model and
requirements to operate of test HPC resources.

## Documentation

For complete documentation regarding all aspects of deployment and administration of
Jacamar CI please see [ecp-ci.gitlab.io](https://ecp-ci.gitlab.io/docs/admin.html#jacamar-ci).

## Quick Start

If new to Jacamar CI we recommend viewing the
[administrator tutorial](https://ecp-ci.gitlab.io/docs/admin/jacamar/tutorial.html)
before continuing.

### Installation

See our [documentation](https://ecp-ci.gitlab.io/docs/admin/jacamar/deployment.html#packages)
on installing the release RPM. However, to build from source you will require:

* Bash
* Git versions 2.9+
* Go versions 1.16+ (see [official instructions](https://golang.org/doc/install))
* libc
* [libseccomp](https://github.com/seccomp/libseccomp)
* Make

```Console
git clone https://gitlab.com/ecp-ci/jacamar-ci.git
cd jacamar-ci
make build
make install PREFIX=/usr/local
```

The official GitLab Runner supports the custom executor with their releases;
however, there is a [minor patch](https://gitlab.com/ecp-ci/jacamar-ci/-/blob/develop/build/package/rpm/patches/runner_trusted.patch)
required in order to establish a minimal set of trusted (cannot
be influenced by the user) job variables.  As such you will also need to build
and install a patched version of the runner. To better support this process we've
also created a local [Spack](https://spack.io/) repository.

```Console
spack repo add $(pwd)/build/package/Spack/jacamar-repo
spack install gitlab-runner+jacamar
```

Following the above commands will create a `gitlab-runner` package you can use
for testing. Remember in our case the version of the runner only matters
with regard to the `gitlab-runner run` command (though there will need to
be a runner available on the user's `PATH`).

Please note that once Jacamar is ready for production we aim to further limit
the modifications to the runner with an aim to simply conforming to an
upstream release.

### Configuration

If you've administered a GitLab Runner before, the
[configuration](https://docs.gitlab.com/runner/configuration/advanced-configuration.html)
will be familiar. With Jacamar, it is no different as it not only relies upon
specific management of the upstream runner but also its own configuration. Both
configurations leverage [TOML](https://github.com/toml-lang/toml).

#### GitLab Runner

This example targets the `jacamar` application as we wish to  leverage the supported
[authorization and downscoping mechanisms](https://ecp-ci.gitlab.io/docs/admin/jacamar/auth.html).

```TOML
[[runners]]
  name = "Custom Executor Example"
  url = "https://gitlab.example.com/"
  token = "T0k3n"
  executor = "custom"
  [runners.custom]
    config_exec = "jacamar"
    config_args = ["config", "--configuration", "/etc/gitlab-runner/custom-config.toml"]

    prepare_exec = "jacamar"
    prepare_args = ["prepare"]

    run_exec = "jacamar"
    run_args = ["run"]

    cleanup_exec = "jacamar"
    cleanup_args = ["cleanup", "--configuration", "/etc/gitlab-runner/custom-config.toml"]
```

#### Jacamar

You will notice a Jacamar specific configuration is required
(`--configuration /etc/gitlab-runner/custom-config.toml`)
to account for a plethora of configuration options:

```TOML
[general]
executor = "slurm"
data_dir = "/ecp"

[auth]
downscope = "setuid"
```

Please see the [configuration documentation](https://ecp-ci.gitlab.io/docs/admin/jacamar/configuration.html)
for a complete list of advanced configuration options at your disposal.
