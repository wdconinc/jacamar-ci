#!/usr/bin/env bash

set -eo pipefail
set +o noclobber

export CI_PROJECT_DIR="/builds/ecp-ci/jacamar-ci"
export PAV_CI_DIR="${CI_PROJECT_DIR}"
export PAV_TMP_DIR="/tmp/jacamar-ci"
export PAV_CONFIG_DIR="${CI_PROJECT_DIR}/test/pavilion"
export PATH="/home/fluxuser/.pyenv/shims:/home/fluxuser/.pyenv/bin:/usr/local/bin:/opt/jacamar/bin:${PATH}"

source "${PAV_TMP_DIR}/test/pavilion/run/functions.bash"

migrate
mock_gl_api
working_dir

chown -R fluxuser:fluxuser "${PAV_CONFIG_DIR}"

vars=$(env | grep FLUX)
for v in $vars
do
  echo "export ${v}" >> /home/fluxuser/.bashrc
done

su fluxuser -c "source ${PAV_CI_DIR}/test/pavilion/run/functions.bash && pav_series" && rs=0 || rs=1
relocate
exit $rs
