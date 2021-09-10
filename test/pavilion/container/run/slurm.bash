#!/usr/bin/env bash

# Execute Pavilion tests within a containers.

set -eo pipefail
set +o noclobber

source /tmp/jacamar-ci/test/pavilion/container/run/functions.bash

mkdir /builds && chmod 777 /builds
cp /usr/local/sbin/* /usr/local/bin

sacctmgr -i create user user name=user || echo "Added user"
supervisorctl restart slurmctld > /dev/null

migrate
mock_gl_api

su user -c "source ${PAV_CI_DIR}/test/pavilion/container/run/functions.bash && pav_series" && rs=0 || rs=1
relocate

exit $rs
