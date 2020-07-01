#!/usr/bin/env bash

mkdir -p binaries

rm -rf gitlab-runner
git clone https://gitlab.com/ecp-ci/gitlab-runner.git

pushd gitlab-runner
    git checkout -b custom-executor-stable origin/custom-executor-stable
    make build_simple
    ./out/binaries/gitlab-runner --version
    mv out/binaries/gitlab-runner ../binaries
popd
