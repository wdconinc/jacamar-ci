#!/usr/bin/env bash

# Test and build RPM file from CI jobs.

set -eo pipefail

lint() {
  rpmlint ${CI_PROJECT_DIR}/${JACAMAR_CI_RPM_SPEC}
}

build() {
  # rpmdev-setuptree
  mkdir -p ${HOME}/rpmbuild/{BUILD,RPMS,SOURCES,SPECS,SRPMS}

  tmpdir=$(dirname $(mktemp -u))

  mkdir ${tmpdir}/jacamar-ci-v${VERSION}
  rsync -av --exclude '.git/' . ${tmpdir}/jacamar-ci-v${VERSION} > /dev/null

  pushd ${tmpdir} > /dev/null
    tar -czf \
      ${HOME}/rpmbuild/SOURCES/jacamar-ci-v${VERSION}.tar.gz \
      ${CI_PROJECT_NAME}-v${VERSION}
    rm -rf ${tmpdir}/jacamar-ci-v${VERSION}
  popd >/dev/nul

  cp ${CI_PROJECT_DIR}/${JACAMAR_CI_RPM_SPEC} \
    ${HOME}/rpmbuild/SPECS/jacamar-ci.spec

  # In order to support potentially older build environment we must
  # also define all variables here as opposed to relying on the defaults
  # found in the spec file.
  pushd ${HOME}/rpmbuild
    rpmbuild -bb SPECS/jacamar-ci.spec \
      --define "_topdir `pwd`" \
      --define "_version ${VERSION}" \
      --define "_opt_prefix /opt" \
      --define "debug_package %{nil}"
  popd
}

container-run() {
  ci_dir="/builds/ecp-ci/jacamar-ci"

  echo "Running RPM Build in ${CONTAINER_RUNTIME}..."
  ${CONTAINER_RUNTIME} run \
    --rm \
    -v "${CI_PROJECT_DIR}:${ci_dir}:z" \
    -e "CI_PROJECT_DIR=${ci_dir}" \
    -e "CI_PROJECT_NAME=${CI_PROJECT_NAME}" \
    -e "JACAMAR_CI_RPM_SPEC=${JACAMAR_CI_RPM_SPEC}" \
    -w ${ci_dir} \
    -t ${BUILD_IMG} \
    bash -c "make release"

  rm -rf rpmbuild/
}

copy-rpms() {
    mkdir -p ${CI_PROJECT_DIR}/rpms

    cp -R ${HOME}/rpmbuild/RPMS/$(uname -m)/* \
        ${CI_PROJECT_DIR}/rpms
}

release() {
  GOARCH=$(go env GOARCH)

  tar -cJf \
    jacamar-ci-v${VERSION}-${GOARCH}.tar.xz \
    rpms/

  sha256sum jacamar-ci-v${VERSION}-${GOARCH}.tar.xz
}

case "${1}" in
  ci)
    lint
    build
    copy-rpms
    ;;
  container)
    container-run
    ;;
  release)
    build
    copy-rpms
    release
    ;;
  *)
    echo "Invalid argument: ${0} (ci|container|release)"
    exit 1
    ;;
esac
