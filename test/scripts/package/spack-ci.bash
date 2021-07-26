#!/usr/bin/env bash

# Test locally maintained Spack packages as part of a CI job.

set -eo pipefail

# Installs dependencies for Ubuntu base image
apt-get update
apt-get install -y \
  autoconf \
  bzip2 \
  lbzip2 \
  patch \
  pkgconf \
  python3 \
  unzip

# Libseccomp installed through apt. Spack package gitlab-runner finds it through this env var
export PKG_CONFIG_PATH=$PKG_CONFIG_PATH:/usr/lib/x86_64-linux-gnu/pkgconfig/

git clone --depth 1 https://github.com/spack/spack --branch releases/v0.16 --single-branch /spack

source /spack/share/spack/setup-env.sh

spack env create ci-test
spack cd -e ci-test
spack env activate .
spack repo add ${CI_PROJECT_DIR}/build/package/spack/jacamar-repo
spack external find \
  autoconf \
  automake \
  git \
  go \
  pkgconf \
  python  \
  tar
spack install --fail-fast jacamar-ci
spack test run
spack test results -l
