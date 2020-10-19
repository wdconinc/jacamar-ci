#!/usr/bin/env bash

# Test locally maintained Spack pacakges as part of a CI job.

set -eo pipefail
set -o xtrace 
 
git clone https://github.com/spack/spack --branch develop --single-branch spack
cd spack && git checkout ${SPACK_COMMIT} && cd ..
source spack/share/spack/setup-env.sh

pushd ${CI_PROJECT_DIR}/test/spack/gitlab
    spack env activate .
    spack install jacamar-ci ^gitlab-runner +jacamar+federation
popd
