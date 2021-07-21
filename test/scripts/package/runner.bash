#!/usr/bin/env bash

# Test and build RPM file from CI jobs.

set -eo pipefail

[ -z "$CI_PROJECT_DIR" ] && export CI_PROJECT_DIR=$(pwd)

build() {
  # rpmdev-setuptree
  mkdir -p ${CI_PROJECT_DIR}/rpmbuild/{BUILD,RPMS,SOURCES,SPECS,SRPMS}

  cp \
    ${CI_PROJECT_DIR}/build/package/rpm/runner-repack/gitlab-runner.spec \
    ${CI_PROJECT_DIR}/rpmbuild/SPECS/gitlab-runner.spec

  pushd ${CI_PROJECT_DIR}/rpmbuild
    rpmbuild -ba SPECS/gitlab-runner.spec \
      --define "_topdir `pwd`" \
      --define "debug_package %{nil}" \
      --undefine "_disable_source_fetch"
  popd
}

docker-run() {
  ci_dir="/builds/ecp-ci/jacamar-ci"

  echo "Running Runner-RPM Build in Docker..."
  docker run \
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
    ${CI_PROJECT_DIR}/rpmbuild/{RPMS/$(uname -m),SRPMS}/* \
    ${CI_PROJECT_DIR}/rpms

  GOARCH=$(go env GOARCH)

  tar \
    -cJf \
    gitlab-runner-${GOARCH}.tar.xz \
    rpms/

  sha256sum gitlab-runner-${GOARCH}.tar.xz
}

case "${1}" in
  docker)
    docker-run
    ;;
  release)
    build
    release
    ;;
  *)
    echo "Invalid argument: ${0} (docker|release)"
    exit 1
    ;;
esac
