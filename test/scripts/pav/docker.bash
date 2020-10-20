#!/usr/bin/env bash

# Executor Pavilion tests within Docker container.

set -eo pipefail
set +o noclobber

[ -z "${ROOT_DIR}" ] && ROOT_DIR=$(pwd)
export PAV_CONFIG_DIR="${ROOT_DIR}/test/pavilion/docker"

test() {
    chmod -R 755 ${PAV_CONFIG_DIR}/scripts \
        ${ROOT_DIR}/test/pavilion/shared/scripts \
        ${PAV_CONFIG_DIR}/configs

    pav_image="registry.gitlab.com/ecp-ci/jacamar-ci/pav-tester:latest"
    docker pull ${pav_image}

    echo "Testing Auth..."
    docker run \
        -v ${ROOT_DIR}:/builds/ecp-ci/jacamar-ci \
        -v ${ROOT_DIR}/binaries:/usr/local/sbin \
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
        -v ${ROOT_DIR}:/builds/ecp-ci/jacamar-ci \
        -v ${ROOT_DIR}/binaries:/usr/local/sbin \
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
        -v ${ROOT_DIR}:/builds/ecp-ci/jacamar-ci \
        -v ${ROOT_DIR}/binaries:/usr/local/sbin \
        -e "CI_PROJECT_DIR=/builds/ecp-ci/jacamar-ci" \
        -t ${pav_image} \
        bash -c "cd /builds/ecp-ci/jacamar-ci/test/pavilion/docker && \
                pav status --all --limit 1000 && \
                pav status -a -l 1000 | if grep -q FAIL; then exit 1; fi"
}

clean() {
    pushd ${PAV_CONFIG_DIR}/working_dir
	    ls | grep -v .gitignore | xargs rm -rf
    popd
}

 case "${1}" in
    test)
        test
        ;;
    clean)
        clean
        ;;
    *)
        echo "Invalid argument: ${0} (build|clean)"
        exit 1
    ;;
 esac
