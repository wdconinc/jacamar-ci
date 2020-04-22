#!/usr/bin/env bash

set -eo pipefail
set +o noclobber

# Due to issues with codeclimate we will run go vet manually
# https://github.com/codeclimate-community/codeclimate-govet/issues/25
go vet ./...

go test -cover -timeout 2m -v ./...
