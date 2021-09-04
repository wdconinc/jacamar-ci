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

# CI/CD Variables used in local scripts
ifeq ($(CI_PROJECT_DIR),)
	export CI_PROJECT_DIR=${ROOT_DIR}
endif
ifeq ($(CI_PROJECT_NAME),)
	export CI_PROJECT_NAME=jacamar-ci
endif

# Container images and RPMs
export BUILD_IMG=registry.gitlab.com/ecp-ci/jacamar-ci/centos7-builder:1.16.6
export PAVILION_IMG=registry.gitlab.com/ecp-ci/jacamar-ci/pav-tester:1.16.6
export SLURM_IMG=registry.gitlab.com/ecp-ci/jacamar-ci/slurm-tester:20.11.3
export GO_IMG=registry.gitlab.com/ecp-ci/jacamar-ci/go-tester:1.16.6
export RUNNER_IMG=registry.gitlab.com/gitlab-org/gitlab-runner/ci:1.13.8-13
export JACAMAR_CI_RPM_SPEC=build/package/rpm/standard-release/jacamar-ci.spec

# Identify container runtime support
ifeq ($(CONTAINER),)
	CONTAINER := $(shell if command -v podman &> /dev/null; then echo "podman"; else echo "docker"; fi)
endif
export CONTAINER_RUNTIME=${CONTAINER}

# Version variables.
GITCOMMIT := $(shell ./test/scripts/gitcommit.bash)
GITBRANCH := $(shell git rev-parse --abbrev-ref HEAD 2>/dev/null)
GOVERSION := $(shell go version | cut -c12- | awk '{ gsub (" ", "-", $$0); print}')
BUILDDATE := $(shell date -u +"%Y-%m-%dT%T%z")
ifndef GITCOMMIT
VERSION ?= $(shell cat VERSION)
else
VERSION ?= $(shell cat VERSION).pre.${GITCOMMIT}
endif

# Go variables.
GOCMD := go
CGO_ENABLED = 1
LDFLAGS = -X ${INTERNAL_PKG}/version.version=${VERSION} \
		  -X ${INTERNAL_PKG}/version.gitCommit=${GITCOMMIT} \
		  -X ${INTERNAL_PKG}/version.gitBranch=${GITBRANCH} \
		  -X ${INTERNAL_PKG}/version.goVersion=${GOVERSION} \
		  -X ${INTERNAL_PKG}/version.buildDate=${BUILDDATE} \
		  -s \
		  -w

###################
# Build & Install #
###################

.PHONY: all
all: #B Build and install all applications locally.
	$(MAKE) build
	$(MAKE) install

.PHONY: build
build: #B  Build all applications locally in project builds directory.
	$(MAKE) build-dir
	$(MAKE) build-jacamar
	$(MAKE) build-auth

.PHONY: build-jacamar
build-jacamar: #B Build jacamar application only.
	CGO_ENABLED=0 ${GOCMD} build \
		-trimpath \
		-ldflags "${LDFLAGS}" \
		-tags netgo,osusergo,getent \
		-o ${BUILDDIR}jacamar \
		cmd/jacamar/main.go

.PHONY: build-auth
build-auth: #B Build jacamar-auth application only.
	${GOCMD} build \
		-trimpath \
		-ldflags '${LDFLAGS}' \
		-tags netgo \
		-o ${BUILDDIR}jacamar-auth \
		cmd/jacamar-auth/main.go

.PHONY: build-dir
build-dir: #B Create target build directory if not present.
	mkdir -p ${BUILDDIR}

.PHONY: install
install: #B Install all applications locally at PREFIX.
	install -d $(INSTALL_PREFIX)/bin
	install -m 755 ${BUILDDIR}jacamar $(INSTALL_PREFIX)/bin
	install -m 755 ${BUILDDIR}jacamar-auth $(INSTALL_PREFIX)/bin

#############
# Packaging #
#############

.PHONY: rpm-ci
rpm-ci: #P Generate RPM directory/tar during CI workflow only.
	VERSION=${VERSION} bash ./test/scripts/package/rpm.bash ci

.PHONY: rpm-container
rpm-container: #P Generate RPM directory/tar via a container.
	VERSION=${VERSION} bash ./test/scripts/package/rpm.bash container

.PHONY: release
release: #P Generate release RPM directory/tar locally.
	$(MAKE) clean
	VERSION=${VERSION} bash ./test/scripts/package/rpm.bash release

.PHONY: rpm-caps-ci
rpm-caps-ci: #P Generate RPM directory/tar during CI workflow only for official runner deployments with capabilities.
	$(MAKE) rpm-ci JACAMAR_CI_RPM_SPEC="build/package/rpm/runner-capabilities/jacamar-ci.spec"

.PHONY: rpm-caps-container
rpm-caps-container: #P Generate RPM directory/tar via a container for official runner deployments with capabilities.
	$(MAKE) rpm-container JACAMAR_CI_RPM_SPEC="build/package/rpm/runner-capabilities/jacamar-ci.spec"

.PHONY: release-caps
release-caps: #P Generate release RPM directory/tar locally for official runner deployments with capabilities.
	$(MAKE) release JACAMAR_CI_RPM_SPEC="build/package/rpm/runner-capabilities/jacamar-ci.spec"

.PHONY: rpm-runner-container
rpm-runner-container: #P Generate RPM directory/tar via a container for a minimally repackaged runner.
	bash ./test/scripts/package/runner.bash container

.PHONY: release-runner
release-runner: #P Generate release RPM directory/tar locally for a minimally repackaged runner.
	$(MAKE) clean
	bash ./test/scripts/package/runner.bash release

.PHONY: spack-ci
spack-ci: #P Test Spack packages during CI workflow only.
	@bash ./test/scripts/package/spack-ci.bash

.PHONY: spack-container
spack-container: #P Test Spack packages in a container.
	@echo "Running Spack builds in ${CONTAINER_RUNTIME}"
	${CONTAINER_RUNTIME} run \
		--rm \
		-v "${CI_PROJECT_DIR}:/builds/ecp-ci/jacamar-ci:z" \
		-e "CI_PROJECT_DIR=/builds/ecp-ci/jacamar-ci" \
		-e "CI_PROJECT_NAME=${CI_PROJECT_NAME}" \
		-e "JACAMAR_CI_RPM_SPEC=${JACAMAR_CI_RPM_SPEC}" \
		-w /builds/ecp-ci/jacamar-ci \
		-t ${GO_IMG} \
		bash -c "make spack-ci"

###########
# Testing #
###########

.PHONY: test 
test: #T Run entire Go test suite locally, coverage report generated.
	${GOCMD} test -p 1 -coverprofile ${COVER_REPORT} -cover -tags netgo -timeout 2m -v ./... \
		&& ${GOCMD} tool cover -func=${COVER_REPORT}

.PHONY: test-package
test-package: #T Run Go test targeting specific package (e.g., 'test-package PKG=internal/configure')
	${GOCMD} test -p 1 -tags netgo -timeout 2m -v ./${PACKAGE}

.PHONY: test-container
test-container: #T Run entire Go test suite using defined container runtime.
	@bash ./test/scripts/test_container.bash test ${PACKAGE}

.PHONY: test-quality
test-quality: #T Go static linting (requires: https://github.com/golangci/golangci-lint).
	golangci-lint --version
	golangci-lint run

.PHONY: test-security
test-security: #T Go security check (requires: https://github.com/securego/gosec).
	gosec --version
	gosec -exclude-dir=tools -exclude-dir=test  -exclude-dir=build ./...

.PHONY: pav-container-auth
pav-container-auth: #T Test jacamar-auth functionality using Pavilion2 via a container.
	@bash ./test/pavilion/run-container.bash auth

.PHONY: pav-container-build
pav-container-build: #T Test build application for targeted Pavilion2 testing via a container.
	@bash ./test/pavilion/run-container.bash build

.PHONY: pav-container-capabilities
pav-container-capabilities: #T Test jacamar-auth with Linux capabilities using Pavilion2 via a container.
	@bash ./test/pavilion/run-container.bash capabilities

.PHONY: pav-container-jacamar
pav-container-jacamar: #T Test jacamar application using Pavilion2 via a container.
	@bash ./test/pavilion/run-container.bash jacamar

.PHONY: pav-container-slurm
pav-container-slurm: #T Testing Slurm executor using Pavilion2 via a container.
	@bash ./test/pavilion/run-container.bash slurm

.PHONY: pav-container-su
pav-container-su: #T Test jacamar-auth with Linux su(1) using Pavilion2 via a container.
	@bash ./test/pavilion/run-container.bash su

.PHONY: pav-container-seccomp
pav-container-seccomp: #T Test seccomp filters using Pavilion2 via a container.
	@bash ./test/pavilion/run-container.bash seccomp

.PHONY: pav-container-sudo
pav-container-sudo: #T Test jacamar-auth with Linux sudo(8) using Pavilion2 via a container.
	@bash ./test/pavilion/run-container.bash sudo

.PHONY: pav-container-clean
pav-container-clean: #T Clean up all working directories from general testing.
	@bash ./test/pavilion/run-container.bash clean

# OLCF Testing
.PHONY: pav-olcf-ascent
pav-olcf-ascent: #T Ascent machine specific testing using Pavilion2 locally.
	@bash ./test/pavilion/run-olcf.bash ascent

.PHONY: pav-ascent-clean
pav-olcf-clean: #T Clean up all working directories from OLCF specific testing.
	@bash ./test/pavilion/run-olcf.bash clean

#################
# Miscellaneous #
#################

.PHONY: clean
clean: #M Remove all temporary build, packaging, and testing objects.
	${GOCMD} clean
	rm -rf $(BUILDDIR) rpmbuild/ rpms/
	rm -f ${COVER_REPORT}
	rm -rf jacamar-ci-v*.tar.xz gitlab-runner-*.tar.xz

.PHONY: version
version: #M Display current version and Git details.
	@echo Version: ${VERSION}
	@echo Git Commit: ${GITCOMMIT}
	@echo Git Branch: ${GITBRANCH}
	@echo Go Version: ${GOVERSION}
	@echo Built: ${BUILDDATE}

.PHONY: mocks
mocks: #M Rebuild all mock interfaces (requires: https://github.com/golang/mock).
	bash ./test/scripts/mocks.bash

.PHONY: coverage
coverage: #M Analyze Go coverage profile
	${GOCMD} tool cover -func=${COVER_REPORT}

.PHONY: help
help:
	@echo "Usage: make [target] ..."
	@printf "\nBuild & Install:\n"
	@sed -ne '/@sed/!s/#B //p' $(MAKEFILE_LIST)
	@printf "\nTest:\n"
	@sed -ne '/@sed/!s/#T //p' $(MAKEFILE_LIST)
	@printf "\nPackage:\n"
	@sed -ne '/@sed/!s/#P //p' $(MAKEFILE_LIST)
	@printf "\nMiscellaneous:\n"
	@sed -ne '/@sed/!s/#M //p' $(MAKEFILE_LIST)
