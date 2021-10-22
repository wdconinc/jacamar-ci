#!/usr/bin/env bash

# Execute Pavilion tests within a containers.

set -eo pipefail
set +o noclobber

source /tmp/jacamar-ci/test/pavilion/container/run/functions.bash

migrate
mock_gl_api
pav_series
rs=$?
relocate

exit $rs
