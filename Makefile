SHELL := bash
.ONESHELL:
.DELETE_ON_ERROR:
.DEFAULT_GOAL := build
MAKEFLAGS += --no-builtin-rules

# Project & structure variables.
PKG = gitlab.com/ecp-ci/jacamar-ci
INTERNAL_PKG = ${PKG}/internal
COVER_REPORT := cover.out
BUILDDIR ?= binaries/
ROOT_DIR := $(shell dirname $(realpath $(firstword $(MAKEFILE_LIST))))
ifeq ($(PREFIX),)
	PREFIX := /usr/local
endif
INSTALL_PREFIX := $(if $(DESTDIR),$(DESTDIR)/$(PREFIX),$(PREFIX))

# Version variables.
GITCOMMIT := $(shell git log --pretty=format:'%h' -n 1)$(shell git diff --quiet || echo '%')
GITBRANCH := $(shell git rev-parse --abbrev-ref HEAD)
GOVERSION := $(shell go version | cut -c12- | awk '{ gsub (" ", "-", $$0); print}')
GOARCH := $(shell go env GOARCH)
BUILDDATE := $(shell date -u +"%Y-%m-%dT%T%z")
VERSION ?= $(shell cat VERSION).pre${GITCOMMIT}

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

.PHONY: all
all:
	$(MAKE) build
	$(MAKE) install

#
# Build & Install
#
.PHONY: build
build:
	mkdir -p ${BUILDDIR}
	${GOCMD} build -ldflags "${LDFLAGS}" -o ${BUILDDIR}jacamar cmd/jacamar/main.go
	${GOCMD} build -ldflags "${LDFLAGS}" -o ${BUILDDIR}jacamar-auth cmd/jacamar-auth/main.go

.PHONY: install
install:
	install -d $(INSTALL_PREFIX)/bin
	install -m 755 ${BUILDDIR}jacamar $(INSTALL_PREFIX)/bin
	install -m 755 ${BUILDDIR}jacamar-auth $(INSTALL_PREFIX)/bin

#
# Packaging
#
.PHONY: package
package:
	VERSION=${VERSION} GOARCH=${GOARCH} bash ./test/scripts/package/tar.bash

.PHONY: rpm-ci
rpm-ci:
	VERSION=${VERSION} bash ./test/scripts/package/rpm.bash ci

.PHONY: rpm-release
rpm-release:
	VERSION=${VERSION} bash ./test/scripts/package/rpm.bash release

#
# Testing
#
.PHONY: test-all
test-all:
	$(MAKE) test
	$(MAKE) test-quality

.PHONY: test 
test:
	${GOCMD} test -p 1 -coverprofile ${COVER_REPORT} -cover -timeout 2m -v ./...

.PHONY: test-quality
test-quality: 
	# https://github.com/golangci/golangci-lint
	golangci-lint --version
	golangci-lint run \
		-E bodyclose \
		-E dogsled \
		-E dupl \
		-E errcheck \
		-E funlen \
		-E gocognit \
		-E goconst \
		-E godot \
		-E godox \
		-E gofmt \
		-E gosec \
		-E maligned \
		-E misspell \
		-E nakedret \
		-E scopelint \
		-E unparam \
		-E whitespace

.PHONY: coverage
coverage:
	${GOCMD} tool cover -func=${COVER_REPORT}

#
# Pavilion Testing
#

.PHONY: pav-docker
pav-docker:
	@bash ./test/scripts/pav_docker.bash

.PHONY: pav-docker-clean
pav-docker-clean:
	@pushd test/pavilion/docker/working_dir
	ls | grep -v .gitignore | xargs rm -rf
	@popd

# Install Pavilion for testing requirements.
.PHONY: prep-pavilion
prep-pavilion:
	@rm -rf pavilion2
	@git clone https://github.com/hpc/pavilion2.git
	@pushd pavilion2
	@git checkout -fq dde1d79072ef8580ec571af4eadb6e6e8009be36
	@git submodule update --init --recursive
	@popd

# ALCF Testing
PAV_CONFIG_DIR := ${ROOT_DIR}/test/pavilion/aclf
.PHONY: pav-theta
pav-theta:
	python test/pavilion/shared/sequence.py \
		${ROOT_DIR}/test/pavilion/alcf/tests/theta.yaml \
		${ROOT_DIR}/test/pavilion/alcf
	pav status -a -l 1000 | if grep -q FAIL; then exit 1; fi

.PHONY: pav-alcf-clean
pav-alcf-clean:
	@pushd test/pavilion/alcf/working_dir
	ls | grep -v .gitignore | xargs rm -rf
	@popd

# OLCF Testing
PAV_CONFIG_DIR := ${ROOT_DIR}/test/pavilion/oclf
.PHONY: pav-ascent
pav-ascent:
	python test/pavilion/shared/sequence.py \
		${ROOT_DIR}/test/pavilion/olcf/tests/ascent.yaml \
		${ROOT_DIR}/test/pavilion/olcf
	pav status -a -l 1000 | if grep -q FAIL; then exit 1; fi

.PHONY: pav-olcf-clean
pav-olcf-clean:
	@pushd test/pavilion/olcf/working_dir
	ls | grep -v .gitignore | xargs rm -rf
	@popd

#
# Misc.
#
.PHONY: clean
clean:
	${GOCMD} clean
	rm -rf $(BUILDDIR)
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
	bash ./test/scripts/mocks.bash
