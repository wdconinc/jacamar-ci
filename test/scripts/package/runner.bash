#!/usr/bin/env bash

# Test and build RPM file from CI jobs.

set -eo pipefail

[ -z "$CI_PROJECT_DIR" ] && CI_PROJECT_DIR=$(pwd)

# In order to support potentially older build environment we must
# also define all variables here as opposed to relying on the defaults
# found in the spec file.
rpmbuild -bb "${CI_PROJECT_DIR}/build/package/rpm/runner-repack/gitlab-runner.spec" \
  --define "_topdir ${RPMBUILD_DIR}/rpmbuild" \
  --define "debug_package %{nil}" \
  --define "_version 14.1.0" \
  --define "_branch 14-1-stable" \
  --define "_hash 8925d9a06fd8e452e2161a768462652a2a13111f" \
  --undefine "_disable_source_fetch"

cp -R ${RPMBUILD_DIR}/rpmbuild/RPMS/$(uname -m)/* \
    ${CI_PROJECT_DIR}/rpms
sha256sum ${CI_PROJECT_DIR}/rpms/*
