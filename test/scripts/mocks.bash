#!/usr/bin/env bash

# Re-build all mock files (https://github.com/golang/mock)

set -eo pipefail
set -o xtrace

mockgen() {
    "$(go env GOPATH)/bin/mockgen" \
        -source="internal/$1" \
        -destination="test/mocks/$2" \
        -package="$3"
}

mockgen authuser/authuser.go mock_authuser/mock_authuser.go mock_authuser
mockgen authuser/validation/validation.go mock_validation/mock_validation.go mock_validation
mockgen batch/batch.go mock_batch/mock_batch.go mock_batch
mockgen command/command.go mock_command/mock_command.go mock_command
mockgen command/signal.go mock_command/mock_signaler.go mock_command
mockgen configure/configure.go mock_configure/mock_configure.go mock_configure
mockgen executors/executors.go mock_executors/mock_executors.go mock_executors
mockgen logging/logging.go mock_logging/mock_logging.go mock_logging
mockgen logging/msg.go mock_logging/mock_msg.go mock_logging
mockgen runmechanisms/runmechanisms.go mock_runmechanisms/mock_run.go mock_runmechanisms
mockgen jobtoken/context.go mock_jobtoken/mock_jobtoken.go mock_jobtoken
mockgen overrides/overrides.go mock_overrides/mock_overrides.go mock_overrides
