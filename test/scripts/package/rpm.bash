#!/usr/bin/env bash

# Test and build RPM file from CI jobs.

set -eo pipefail
set -o xtrace

[ -z "$CI_PROJECT_DIR" ] && export CI_PROJECT_DIR=$(pwd)

lint() {
    rpmlint ${CI_PROJECT_DIR}/build/package/rpm/jacamar-ci.spec
}

build() {
    rm -rf ${HOME}/rpmbuild
    rpmdev-setuptree

    cp \
        ${CI_PROJECT_DIR}/build/package/rpm/jacamar-ci.spec \
        ${HOME}/rpmbuild/SPECS/jacamar-ci.spec

    tar \
        --transform="s,jacamar-ci/,jacamar-ci-v${VERSION}/," \
        -C "${CI_PROJECT_DIR}/.." \
        -czf \
        ${HOME}/rpmbuild/SOURCES/jacamar-ci-v${VERSION}.tar.gz \
        jacamar-ci

    pushd ${HOME}/rpmbuild
        rpmbuild -ba SPECS/jacamar-ci.spec \
            --define "_version ${VERSION}"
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
