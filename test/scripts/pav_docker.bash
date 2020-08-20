#!/usr/bin/env bash

# Executor Pavilion tests within Docker container.

set -eo pipefail
set +o noclobber

chmod -R 755 test/pavilion/docker/scripts test/pavilion/shared/scripts
chmod -R 700 test/pavilion/docker/configs

pav_image="registry.gitlab.com/ecp-ci/jacamar-ci/pav-tester:dde1d79"
docker pull ${pav_image}

echo "Testing Auth..."
docker run \
    -v $(pwd):/builds/ecp-ci/jacamar-ci \
    -v $(pwd)/binaries:/usr/local/sbin \
    -e "CI_PROJECT_DIR=/builds/ecp-ci/jacamar-ci" \
    -t  ${pav_image} \
    bash -c "cd /builds/ecp-ci/jacamar-ci && \
            nohup python -u ./tools/mock-gl-api/gl-api.py > test/pavilion/docker/working_dir/mock_api & \
            cd /builds/ecp-ci/jacamar-ci && \
            python test/pavilion/shared/sequence.py \
                /builds/ecp-ci/jacamar-ci/test/pavilion/docker/tests/auth.yaml \
                /builds/ecp-ci/jacamar-ci/test/pavilion/docker"

echo "Testing Jacamar..."
docker run \
    -v $(pwd):/builds/ecp-ci/jacamar-ci \
    -v $(pwd)/binaries:/usr/local/sbin \
    -e "CI_PROJECT_DIR=/builds/ecp-ci/jacamar-ci" \
    -t ${pav_image} \
    bash -c "cd /builds/ecp-ci/jacamar-ci && \
            nohup python -u ./tools/mock-gl-api/gl-api.py > test/pavilion/docker/working_dir/mock_api & \
            cd /builds/ecp-ci/jacamar-ci && \
            python test/pavilion/shared/sequence.py \
                /builds/ecp-ci/jacamar-ci/test/pavilion/docker/tests/jacamar.yaml \
                /builds/ecp-ci/jacamar-ci/test/pavilion/docker"

echo "Review Results..."
docker run \
    -v $(pwd):/builds/ecp-ci/jacamar-ci \
    -v $(pwd)/binaries:/usr/local/sbin \
    -e "CI_PROJECT_DIR=/builds/ecp-ci/jacamar-ci" \
    -t ${pav_image} \
    bash -c "cd /builds/ecp-ci/jacamar-ci/test/pavilion/docker && \
            pav status --all --limit 1000 && \
            pav status -a -l 1000 | if grep -q FAIL; then exit 1; fi"
