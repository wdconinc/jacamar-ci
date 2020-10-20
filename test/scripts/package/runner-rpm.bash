#!/usr/bin/env bash

# Test and build RPM file from CI jobs.

set -eo pipefail
set -o xtrace

[ -z "$CI_PROJECT_DIR" ] && export CI_PROJECT_DIR=$(pwd)

lint() {
    rpmlint ${CI_PROJECT_DIR}/build/package/rpm/gitlab-runner-ecp.spec
}

build() {
    rm -rf ${HOME}/rpmbuild
    rpmdev-setuptree

    cp \
        ${CI_PROJECT_DIR}/build/package/rpm/gitlab-runner-ecp.spec \
        ${HOME}/rpmbuild/SPECS/gitlab-runner-ecp.spec

    cp \
        ${CI_PROJECT_DIR}/build/package/rpm/patches/runner_federation.patch \
        ${HOME}/rpmbuild/SOURCES/runner_federation.patch

    cp \
        ${CI_PROJECT_DIR}/build/package/rpm/patches/runner_jobenv.patch \
        ${HOME}/rpmbuild/SOURCES/runner_jobenv.patch

    cp \
        ${CI_PROJECT_DIR}/build/package/rpm/patches/runner_trusted.patch \
        ${HOME}/rpmbuild/SOURCES/runner_trusted.patch

    pushd ${HOME}/rpmbuild
        rpmbuild -ba SPECS/gitlab-runner-ecp.spec \
            --define "_version 13.4.0" \
            --define "_sha256sum 40f5224437e66650a5b66ae6041abd5a3745b5edd865c70e8d04278830151ba2" \
            --undefine="_disable_source_fetch"
    popd
}

move() {
    rm -rf ${CI_PROJECT_DIR}/rpms
    mkdir -p ${CI_PROJECT_DIR}/rpms

    mv \
        ${HOME}/rpmbuild/{RPMS/$(uname -m),SRPMS}/* \
        ${CI_PROJECT_DIR}/rpms
}

[ "${1}" == "ci" ] && lint

build
move
