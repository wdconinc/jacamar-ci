SHELL := bash
.ONESHELL:
.DELETE_ON_ERROR:
.DEFAULT_GOAL := build
MAKEFLAGS += --warn-undefined-variables
MAKEFLAGS += --no-builtin-rules

# Project & structure variables.
PKG = gitlab.com/ecp-ci/jacamar-ci
INTERNAL_PKG = ${PKG}/internal
COVER_REPORT := cover.out
BUILDDIR ?= binaries
TESTDIR ?= .test/
ifeq ($(PREFIX),)
	PREFIX := /usr/local
endif
INSTALL_PREFIX := $(if $(DESTDIR),$(DESTDIR)/$(PREFIX),$(PREFIX))

# Version variables.
GITCOMMIT := $(shell git log --pretty=format:'%h' -n 1)$(shell git diff --quiet || echo '%')
GITBRANCH := $(shell git rev-parse --abbrev-ref HEAD)
GOVERSION := $(shell go version | cut -c12- | awk '{ gsub (" ", "-", $$0); print}')
BUILDDATE := $(shell date -u +"%Y-%m-%dT%T%z")
VERSION ?= $(shell cat VERSION)-pre.${GITCOMMIT}

# Go variables.
GOCMD := go
LDFLAGS = -X ${INTERNAL_PKG}/version.version=${VERSION} \
		  -X ${INTERNAL_PKG}/version.gitCommit=${GITCOMMIT} \
		  -X ${INTERNAL_PKG}/version.gitBranch=${GITBRANCH} \
		  -X ${INTERNAL_PKG}/version.goVersion=${GOVERSION} \
		  -X ${INTERNAL_PKG}/version.buildDate=${BUILDDATE} \
		  -s \
		  -w
export CGO_ENABLED := 1

#
# Build & Install
#
.PHONY: all
all: build install

.PHONY: build
build:
	mkdir -p ${BUILDDIR}
	${GOCMD} build -ldflags "${LDFLAGS}" -o ${BUILDDIR}/jacamar cmd/jacamar/main.go
	${GOCMD} build -ldflags "${LDFLAGS}" -o ${BUILDDIR}/jacamar-auth cmd/jacamar-auth/main.go

.PHONY: install
install:
	install -d $(INSTALL_PREFIX)/bin
	install -m 755 ${BUILDDIR}/jacamar $(INSTALL_PREFIX)/bin
	install -m 755 ${BUILDDIR}/jacamar-auth $(INSTALL_PREFIX)/bin

#
# Testing
#
.PHONY: test-all
test-all:
	test test-quality

.PHONY: test 
test:
	mkdir -p ${TESTDIR}
	${GOCMD} test -coverprofile ${COVER_REPORT} -cover -timeout 2m -v ./...

.PHONY: test-quality
test-quality: 
	# https://github.com/golangci/golangci-lint
	golangci-lint --version
	golangci-lint run \
		-E dogsled \
		-E dupl \
		-E funlen \
		-E gocognit \
		-E goconst \
		-E gofmt \
		-E gosec \
		-E maligned \
		-E nakedret \
		-E unparam \
		-E errcheck

.PHONY: coverage
coverage:
	${GOCMD} tool cover -func=${COVER_REPORT}

#
# Misc.
#
.PHONY: clean
clean:
	${GOCMD} clean
	rm -rf $(BUILDDIR)
	rm -rf ${TESTDIR}
	rm ${COVER_REPORT}

.PHONY: version
version:
	@echo Version: ${VERSION}
	@echo Git Commit: ${GITCOMMIT}
	@echo Git Branch: ${GITBRANCH}
	@echo Go Version: ${GOVERSION}
	@echo Built: ${BUILDDATE}

# Rebuild all mocks (https://github.com/golang/mock)
.PHONY: mocks
mocks:
	mockgen -source=internal/runmechanisms/runmechanisms.go -destination=internal/mocks/mock_runmechanisms/mock_run.go -package=mock_runmechanisms
	mockgen -source=internal/authuser/authuser.go -destination=internal/mocks/mock_authuser/mock_authuser.go -package=mock_authuser
	mockgen -source=internal/executors/executors.go -destination=internal/mocks/mock_executors/mock_executors.go -package=mock_executors
	mockgen -source=internal/configure/configure.go -destination=internal/mocks/mock_configure/mock_configure.go -package=mock_configure
	mockgen -source=internal/batch/batch.go -destination=internal/mocks/mock_batch/mock_batch.go -package=mock_batch
	mockgen -source=internal/logging/logging.go -destination=internal/mocks/mock_logging/mock_logging.go -package=mock_logging
	mockgen -source=internal/command/command.go -destination=internal/mocks/mock_command/mock_command.go -package=mock_command

# Install Pavilion for testing requirements.
.PHONY: prep-pavilion
prep-pavilion:
	@rm -rf pavilion2
	@git clone https://github.com/hpc/pavilion2.git
	@pushd pavilion2
	@git checkout -fq 242efc2ceca55fefce8c1416d9618cbb02a3969a
	@git submodule update --init --recursive
	@popd
