export PAV_CI_DIR="/builds/ecp-ci/jacamar-ci"
export PAV_TMP_DIR="/tmp/jacamar-ci"
export PAV_CONFIG_DIR="${CI_PROJECT_DIR}/test/pavilion/container"

migrate() {
    mkdir -p ${PAV_CI_DIR}
    cp -R ${PAV_TMP_DIR} ${PAV_CI_DIR}/..

    # Ensure downscope user has access to view/create test directories.
    chmod -R 755 "${PAV_CI_DIR}"
    chmod 777 "${PAV_CI_DIR}/test/pavilion/container/working_dir"
}

mock_gl_api() {
    nohup python -u ${PAV_CI_DIR}/tools/mock-gl-api/gl-api.py \
      >> ${PAV_CI_DIR}/test/pavilion/container/working_dir/mock_api &
}

pav_series() {
  local result=1

  echo "Running ${PAV_TARGET} series"
  pushd ${PAV_CI_DIR}/test/pavilion/container > /dev/null
      pav series ${PAV_TARGET}
      sleep 5
      pav wait

      # Output organized results for easier visual review.
      printf "\n\n\n"
      pav status --limit 1000 --sort-by id
      printf "\n\n"
      pav status -s

      pav status --limit 1000 | grep -q "FAIL" || result=0
  popd > /dev/null

  echo "Test series exit status: ${result}"

  return $result
}

relocate() {
  echo "Relocating test results: test/pavilion/container"
  cp -R "${PAV_CI_DIR}/test/pavilion/container/working_dir" \
    "${PAV_TMP_DIR}/test/pavilion/container" > /dev/null
}
