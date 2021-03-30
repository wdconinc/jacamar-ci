#!/bin/bash

echo "Test Job - Checking /ecp directories"
cd /ecp/user/builds
namei -l $(pwd)
exit 0
