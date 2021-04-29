#!/usr/bin/env bash

# Test and build RPM file from CI jobs.

set -eo pipefail
set -o xtrace

[ -z "$CI_PROJECT_DIR" ] && export CI_PROJECT_DIR=$(pwd)

RUNNER_VERSION=13.11.0
RUNNER_SHA=7bc15d89f7b0551c4dd236d3ef846cf7840175fa1638fa58d0ccd12f3c04a56b

lint() {
  rpmlint ${CI_PROJECT_DIR}/build/package/rpm/gitlab-runner-ecp.spec
}

build() {
  # rpmdev-setuptree
  mkdir -p ${HOME}/rpmbuild/{BUILD,RPMS,SOURCES,SPECS,SRPMS}

  cp \
    ${CI_PROJECT_DIR}/build/package/rpm/gitlab-runner-ecp.spec \
    ${HOME}/rpmbuild/SPECS/gitlab-runner-ecp.spec

  cp \
    ${CI_PROJECT_DIR}/build/package/rpm/patches/runner_trusted.patch \
    ${HOME}/rpmbuild/SOURCES/runner_trusted.patch

  pushd ${HOME}/rpmbuild
    rpmbuild -ba SPECS/gitlab-runner-ecp.spec \
      --define "_topdir `pwd`" \
      --define "_version ${RUNNER_VERSION}" \
      --define "_sha256sum ${RUNNER_SHA}" \
      --undefine="_disable_source_fetch"
  popd

  # relocate RPMs
  mkdir -p rpmbuild/
  cp -R ${HOME}/rpmbuild/{SPECS,RPMS,SRPMS} rpmbuild/
}

docker-run() {
  ci_dir="/builds/ecp-ci/jacamar-ci"

  echo "Running Runner-RPM Build in Docker..."
  docker run \
    -v ${CI_PROJECT_DIR}:${ci_dir} \
    -e "CI_PROJECT_DIR=${ci_dir}" \
    -w ${ci_dir} \
    -t ${BUILD_IMG} \
    bash -c "make runner-release"

  rm -rf rpmbuild/
}

release() {
  mkdir -p ${CI_PROJECT_DIR}/rpms

  cp \
    ${HOME}/rpmbuild/{RPMS/$(uname -m),SRPMS}/* \
    ${CI_PROJECT_DIR}/rpms

  GOARCH=$(go env GOARCH)

  tar \
    -cJf \
    gitlab-runner-ecp-v${RUNNER_VERSION}-${GOARCH}.tar.xz \
    rpms/

  sha256sum gitlab-runner-ecp-v${RUNNER_VERSION}-${GOARCH}.tar.xz
}

case "${1}" in
  ci)
    lint
    build
    ;;
  docker)
    docker-run
    ;;
  release)
    build
    release
    ;;
  *)
    echo "Invalid argument: ${0} (ci|docker|release)"
    exit 1
    ;;
esac
