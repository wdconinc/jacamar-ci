#!/usr/bin/env bash

# Execute Pavilion tests within a containers.

set -eo pipefail
set +o noclobber

source "${PAV_TMP_DIR}/test/pavilion/run/functions.bash"

pav_series && rs=0 || rs=1
relocate
exit $rs
