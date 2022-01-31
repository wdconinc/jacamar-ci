#!/usr/bin/env bash

# Execute Pavilion tests within a containers.

set -eo pipefail
set +o noclobber

root_dir=$(pwd)
ci_dir="/builds/ecp-ci/jacamar-ci"
tmp_dir="/tmp/jacamar-ci"

#############################
# General testing functions #
#############################

build() {
  echo "Building Jacamar Binaries..."
  ${CONTAINER_RUNTIME} run \
    --rm \
    -v "${root_dir}:${ci_dir}:z" \
    -w ${ci_dir} \
    -t ${BUILD_IMG} \
    bash -c "make build"

  # Enforce permissions, issues can be caused by vbox mounts.
  chmod -R 755 binaries/
}

###########################
# Shell testing functions #
###########################

auth() {
  echo "Testing Jacamar Authorization..."
  ${CONTAINER_RUNTIME} run \
    --rm \
    -v "${root_dir}:${tmp_dir}:z" \
    -v "${root_dir}/binaries:/usr/local/sbin" \
    -e "CI_PROJECT_DIR=${ci_dir}" \
    -e "PAV_TARGET=test-auth" \
    -t  ${PAVILION_IMG} \
    bash -c "bash ${tmp_dir}/test/pavilion/run/general.bash"
}

jacamar() {
  echo "Testing Jacamar + Shell Executor..."
  ${CONTAINER_RUNTIME} run \
    --rm \
    -v "${root_dir}:${tmp_dir}:z" \
    -v "${root_dir}/binaries:/usr/local/sbin" \
    -e "CI_PROJECT_DIR=${ci_dir}" \
    -e "PAV_TARGET=test-jacamar" \
    -u "user" \
    -t ${PAVILION_IMG} \
    bash -c "bash ${tmp_dir}/test/pavilion/run/general.bash"
}

log() {
  echo "Testing Logging..."
  ${CONTAINER_RUNTIME} run \
    --rm \
    -v "${root_dir}:${tmp_dir}:z" \
    -v "${root_dir}/binaries:/usr/local/sbin" \
    -e "CI_PROJECT_DIR=${ci_dir}" \
    -e "PAV_TARGET=test-log" \
    -t  ${PAVILION_IMG} \
    bash -c "bash ${tmp_dir}/test/pavilion/run/general.bash"
}

su_test() {
  echo "Testing Jacamar Authorization + Su Downscoping..."
  ${CONTAINER_RUNTIME} run \
    --rm \
    -v "${root_dir}:${tmp_dir}:z" \
    -v "${root_dir}/binaries:/usr/local/sbin" \
    -e "CI_PROJECT_DIR=${ci_dir}" \
    -e "PAV_TARGET=test-su" \
    -t ${PAVILION_IMG} \
    bash -c "${tmp_dir}/test/pavilion/run/general.bash"
}

seccomp() {
  echo "Testing Jacamar Seccomp..."
  ${CONTAINER_RUNTIME} run \
    --rm \
    -v "${root_dir}:${tmp_dir}:z" \
    -e "CI_PROJECT_DIR=${ci_dir}" \
    -e "PAV_TARGET=test-seccomp" \
    -t  ${PAVILION_IMG} \
    bash -c "${tmp_dir}/test/pavilion/run/general.bash"
}

sudo_test() {
  echo "Testing Sudo Downscoping..."
  ${CONTAINER_RUNTIME} run \
    --rm \
    -v "${root_dir}:${tmp_dir}:z" \
    -v "${root_dir}/binaries:/usr/local/sbin" \
    -e "CI_PROJECT_DIR=${ci_dir}" \
    -e "PAV_TARGET=test-sudo" \
    -t ${PAVILION_IMG} \
    bash -c "${tmp_dir}/test/pavilion/run/sudo.bash"
}

capabilities() {
  echo "Testing Capabilities + Setuid Downscoping..."
  ${CONTAINER_RUNTIME} run \
    --rm \
    -v "${root_dir}:${tmp_dir}:z" \
    -v "${root_dir}/binaries:/usr/local/sbin" \
    -e "CI_PROJECT_DIR=${ci_dir}" \
    -e "PAV_TARGET=test-capabilities" \
    -t ${PAVILION_IMG} \
    bash -c "${tmp_dir}/test/pavilion/run/capabilities.bash"
}

###########################
# Slurm testing functions #
###########################

slurm() {
  echo "Testing Jacamar + Slurm (CLI) Executor..."
  ${CONTAINER_RUNTIME} run \
    -h ernie \
    --rm \
    -v "${root_dir}:${tmp_dir}:z" \
    -v "${root_dir}/binaries:/usr/local/sbin" \
    -e "CI_PROJECT_DIR=${ci_dir}" \
    -e "PAV_TARGET=test-slurm" \
    -t "${SLURM_IMG}" \
    bash -c "${tmp_dir}/test/pavilion/run/slurm.bash"
}

#################
# Function case #
#################

case "${1}" in
  auth)
    auth
    ;;
  build)
    build
    ;;
  capabilities)
    capabilities
    ;;
  capabilities_user)
    capabilities_user
    ;;
  jacamar)
    jacamar
    ;;
  log)
    log
    ;;
  migrate)
    migrate
    ;;
  sacctmgr)
    sacctmgr_update
    ;;
  slurm)
    slurm
    ;;
  su)
    su_test
    ;;
  seccomp)
    seccomp
    ;;
  sudo)
    sudo_test
    ;;
  run)
    run
    ;;
  *)
    echo "Invalid argument: ${0}"
    exit 1
    ;;
esac
