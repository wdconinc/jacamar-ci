#!/usr/bin/env bash

set -eo pipefail
set +o noclobber

if [ "${CUSTOM_ENV_CI_JOB_NAME}" == "prep" ]; then
    bash "${1}"
    exit 0
fi

mkdir -p "/var/tmp/${CUSTOM_ENV_CI_RUNNER_VERSION}"
mv "${1}" "/var/tmp/${CUSTOM_ENV_CI_RUNNER_VERSION}/$2"

pushd "/var/tmp/${CUSTOM_ENV_CI_RUNNER_VERSION}"
    sed -i "s/${CUSTOM_ENV_CI_RUNNER_SHORT_TOKEN}/runShort/g" "${2}"
    sed -i "s/${CUSTOM_ENV_CI_JOB_TOKEN}/ciJobToken/g" "${2}"
    sed -i "s/${CUSTOM_ENV_CI_SERVER_HOST}/gitlab.example.com/g" "${2}"
    sed -i "s/${CUSTOM_ENV_GITLAB_USER_NAME}/user/g" "${2}"
    sed -i "s/${CUSTOM_ENV_GITLAB_USER_EMAIL}/user@example.com/g" "${2}"
    sed -i "s/${CUSTOM_ENV_GITLAB_USER_LOGIN}/user/g" "${2}"

    ci_builds_dir=$(echo "${CUSTOM_ENV_CI_BUILDS_DIR}" | sed -r 's/[\/]+/\\\//g')
    sed -i "s/${ci_builds_dir}/dir/g" "${2}"
    
    # Removing this makes the file easier to read and we don't need to account for it.
    sed -i 's/-----BEGIN CERTIFICATE-----.*-----END CERTIFICATE-----/cert/g' "${2}"
    sed -i "s/${CUSTOM_ENV_GITLAB_FEATURES}/features/g" "${2}"
popd

exit 0
