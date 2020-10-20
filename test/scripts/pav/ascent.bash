#!/usr/bin/env bash

# Executor Pavilion tests on Ascent.

set -eo pipefail
set +o noclobber

[ -z "${ROOT_DIR}" ] && ROOT_DIR=$(pwd)
export PAV_CONFIG_DIR="${ROOT_DIR}/test/pavilion/olcf"

test() {
    chmod -R 700 ${PAV_CONFIG_DIR}/scripts \
        ${ROOT_DIR}/test/pavilion/shared/scripts \
        ${PAV_CONFIG_DIR}/configs

    python test/pavilion/shared/sequence.py \
        ${PAV_CONFIG_DIR}/tests/ascent.yaml \
        ${PAV_CONFIG_DIR}
    
    pav status -a -l 1000 | if grep -q FAIL; then exit 1; fi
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
