#!/usr/bin/env bash

set -eo pipefail
set +o noclobber

GOSEC_VERSION="v2.2.0"

cd /usr/local
wget -O - -q https://raw.githubusercontent.com/securego/gosec/master/install.sh | sh -s ${GOSEC_VERSION}
cd ${CI_PROJECT_DIR}

# Excluding
# G204: Audit use of command execution
gosec -exclude=G204 ./...
