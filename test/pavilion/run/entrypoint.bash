#!/usr/bin/env bash

set -e

export CI_PROJECT_DIR="/builds/ecp-ci/jacamar-ci"
export PAV_CI_DIR="${CI_PROJECT_DIR}"
export PAV_TMP_DIR="/tmp/jacamar-ci"
export PAV_CONFIG_DIR="${CI_PROJECT_DIR}/test/pavilion"
export PATH="${HOME}/.pyenv/shims:${PATH}"

source "${PAV_TMP_DIR}/test/pavilion/run/functions.bash"

migrate
mock_gl_api
working_dir

exec "$@"
