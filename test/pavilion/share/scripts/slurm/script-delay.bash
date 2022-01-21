#!/bin/bash

sleep 3
echo "TEST-DELAYED-OUTPUT" >> ${JACAMAR_CI_SCRIPT_DIR}/slurm-ci-${CUSTOM_ENV_CI_JOB_ID}.out
