#!/bin/bash

set -eo pipefail
set +o noclobber

echo "Running ${1} series"
pushd "${PAV_CONFIG_DIR}" > /dev/null || exit
    pav --quiet series run "${PAV_TARGET}"

    while true; do
        OUTPUT=$(pav --quiet series status s1)
        if echo "$OUTPUT" | grep -q "True"; then
            echo "The task is completed."
            break
        fi
        sleep 15
    done

    # Output organized results for easier visual review.
    printf "\n\n\n"
    pav --quiet status --series
    printf "\n\n"
    pav --quiet status -s

    pav --quiet status --series | grep -q "FAIL" || result=0
    if [ "${result}" -eq "0" ]; then
      pav --quiet status --series | grep -q "RUN_TIMEOUT" && result=1
    fi
popd > /dev/null || exit

echo "Test series exit status: ${result}"
