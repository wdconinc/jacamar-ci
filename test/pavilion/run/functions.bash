migrate() {
    mkdir -p "${PAV_CI_DIR}"
    cp -R "${PAV_TMP_DIR}" "${PAV_CI_DIR}/.."

    # Ensure downscope user has access to view/create test directories.
    chmod -R 755 "${PAV_CI_DIR}"
}

mock_gl_api() {
    pav --quiet mock-api
    sleep 10 # Wait for startup
    cat /tmp/jwks.out 
}

working_dir() {
    # Ensure permissions to support tests in userspace.
    chmod -R 777 "${PAV_CI_DIR}/test/pavilion/working_dir"
}

pav_series() {
  local result=1

  echo "Running ${PAV_TARGET} series"
  pushd ${PAV_CI_DIR}/test/pavilion > /dev/null || exit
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
      pav --quiet status --series | grep -q "RESULTS_ERROR" && result=1
    fi
  popd > /dev/null || exit

  echo "Test series exit status: ${result}"

  return $result
}

relocate() {
  echo "Relocating test results: test/pavilion"

  # Avoid issues copying builds files.
  rm -rf "${PAV_CI_DIR}/test/pavilion/working_dir/builds"

  cp -R "${PAV_CI_DIR}/test/pavilion/working_dir" \
    "${PAV_TMP_DIR}/test/pavilion" > /dev/null

  if [ -z "$(ls -A ${PAV_TMP_DIR}/test/pavilion/working_dir/test_runs)" ]; then
    echo "No test results found"
    exit 1
  fi
}
