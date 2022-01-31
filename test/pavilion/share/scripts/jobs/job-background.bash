#!/bin/bash

echo "start $(date)"
sleep 15&
echo "end $(date)"
touch "/tmp/background-${CUSTOM_ENV_CI_JOB_ID}"
