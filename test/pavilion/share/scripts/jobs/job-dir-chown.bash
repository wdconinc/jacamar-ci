#!/bin/bash

echo "Test Job - Checking /ecp-chown directories"
/sbin/capsh --print
namei -l /ecp-chown/user/builds
exit 0
