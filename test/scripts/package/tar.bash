#!/usr/bin/env bash

# Compress binaries for release.

set -eo pipefail
set -o xtrace

GOARCH=$(go env GOARCH)

make install PREFIX=$(pwd)

tar \
    -cJf \
    jacamar-ci-v${VERSION}-${GOARCH}.tar.xz \
    bin/

rm -rf bin/

sha256sum jacamar-ci-v${VERSION}-${GOARCH}.tar.xz
