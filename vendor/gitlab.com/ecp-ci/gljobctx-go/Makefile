SHELL := bash
.ONESHELL:
.DELETE_ON_ERROR:
.DEFAULT_GOAL := build
MAKEFLAGS += --no-builtin-rules

#
# Project & structure variables.
COVER_REPORT ?= cover.out
ROOT_DIR ?= $(shell dirname $(realpath $(firstword $(MAKEFILE_LIST))))
BUILDDIR ?= binaries/

#
# Go variables.
GOCMD := go
CGO_ENABLED = 0

.PHONY: build
build:
	mkdir -p ${BUILDDIR}
	${GOCMD} build -trimpath -ldflags "-s -w" -tags netgo \
		-o ${BUILDDIR}gljobctx cmd/gljobctx/main.go

.PHONY: test
test:
	GOEXPERIMENT=nocoverageredesign ${GOCMD} test -p 1 -coverprofile ${COVER_REPORT} -cover -tags netgo -timeout 2m -v ./... \
		&& ${GOCMD} tool cover -func=${COVER_REPORT}

.PHONY: test-quality
test-quality:
	golangci-lint run

.PHONY: test-security
test-security:
	gosec -exclude-dir=tools -exclude-dir=test -exclude-dir=.spack-env -exclude-dir=build ./...

.PHONY: check-spdx
check-spdx:
	bash ./test/scripts/check_spdx.bash

.PHONY: check-mod
check-mod:
	${GOCMD} mod tidy
	git diff --exit-code -- go.sum

.PHONY: coverage
coverage:
	${GOCMD} tool cover -func=${COVER_REPORT}

.PHONY: clean
clean:
	rm -rf ${COVER_REPORT} ${BUILDDIR}

.PHONY: vendor
vendor:
	${GOCMD} mod tidy
	${GOCMD} mod vendor

.PHONY: mocks
mocks:
	mockgen -source=internal/web/web.go \
		-destination=test/mocks/mock_web/mock_web.go \
		-package=mock_web
	mockgen -source=gljobctx.go \
		-destination=test/mocks/mock_gljobctx/mock_gljobctx.go \
		-package=mock_gljobctx
