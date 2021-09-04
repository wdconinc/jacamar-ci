#!/usr/bin/env bash

# Test and build RPM file from CI jobs.

set -eo pipefail

[ -z "$CI_PROJECT_DIR" ] && export CI_PROJECT_DIR=$(pwd)

build() {
  # rpmdev-setuptree
  mkdir -p ${HOME}/rpmbuild/{BUILD,RPMS,SOURCES,SPECS,SRPMS}

  cp \
    ${CI_PROJECT_DIR}/build/package/rpm/runner-repack/gitlab-runner.spec \
    ${HOME}/rpmbuild/SPECS/gitlab-runner.spec

  # In order to support potentially older build environment we must
  # also define all variables here as opposed to relying on the defaults
  # found in the spec file.
  pushd ${HOME}/rpmbuild
    rpmbuild -bb SPECS/gitlab-runner.spec \
      --define "_topdir `pwd`" \
      --define "debug_package %{nil}" \
      --define "_version 14.1.0" \
      --define "_branch 14-1-stable" \
      --define "_hash 8925d9a06fd8e452e2161a768462652a2a13111f" \
      --undefine "_disable_source_fetch"
  popd
}

container-run() {
  ci_dir="/builds/ecp-ci/jacamar-ci"

  echo "Running Runner-RPM Build in ${CONTAINER_RUNTIME}..."
  ${CONTAINER_RUNTIME} run \
    -v ${CI_PROJECT_DIR}:${ci_dir} \
    -e "CI_PROJECT_DIR=${ci_dir}" \
    -w ${ci_dir} \
    -t ${RUNNER_IMG} \
    bash -c "make release-runner"

  rm -rf rpmbuild/
}

release() {
  mkdir -p ${CI_PROJECT_DIR}/rpms

  cp \
      ${HOME}/rpmbuild/RPMS/$(uname -m)/* \
      ${CI_PROJECT_DIR}/rpms

  GOARCH=$(go env GOARCH)

  tar \
    -cJf \
    gitlab-runner-${GOARCH}.tar.xz \
    rpms/

  sha256sum gitlab-runner-${GOARCH}.tar.xz
}

case "${1}" in
  container)
    container-run
    ;;
  release)
    build
    release
    ;;
  *)
    echo "Invalid argument: ${0} (container|release)"
    exit 1
    ;;
esac
