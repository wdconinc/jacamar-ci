SHELL := bash
.ONESHELL:
.DELETE_ON_ERROR:
.DEFAULT_GOAL := build
MAKEFLAGS += --no-builtin-rules

#
# Project & structure variables.
PKG = gitlab.com/ecp-ci/jacamar-ci
INTERNAL_PKG = ${PKG}/internal
COVER_REPORT ?= cover.out
BUILDDIR ?= binaries/
ROOT_DIR ?= $(shell dirname $(realpath $(firstword $(MAKEFILE_LIST))))
PREFIX ?= /usr/local
INSTALL_PREFIX ?= $(if $(DESTDIR),$(DESTDIR)/$(PREFIX),$(PREFIX))

#
# CI/CD Variables used in local scripts
ifeq ($(CI_PROJECT_DIR),)
	export CI_PROJECT_DIR=${ROOT_DIR}
endif
ifeq ($(CI_PROJECT_NAME),)
	export CI_PROJECT_NAME=jacamar-ci
endif

#
# Identify container runtime support
CONTAINER_TOOL := $(shell command -v podman >/dev/null && echo "podman" || echo "docker")

#
# Version variables.
GITCOMMIT := $(shell if git status >/dev/null 2>/dev/null; then \
	echo $$(git log --pretty=format:'%h' -n 1 2>/dev/null)$$(git diff --quiet || echo '_'); \
fi)
GITBRANCH := $(shell git rev-parse --abbrev-ref HEAD 2>/dev/null)
GOVERSION := $(shell go version | cut -c12- | awk '{ gsub (" ", "-", $$0); print}')
BUILDDATE := $(shell date -u +"%Y-%m-%dT%T%z")
VERSION := $(if $(GITCOMMIT),$(shell cat VERSION).dev.${GITCOMMIT},$(shell cat VERSION))
GOARCH := $(shell go env GOARCH)
GOOS := $(shell go env GOOS)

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

include build/build.mk
include build/containers/container.mk
include build/package/package.mk
include test/test.mk
include test/pavilion/pav.mk

RED := \033[31m
GREEN := \033[32m
RESET := \033[0m

#
# Miscellaneous
.PHONY: clean
clean: #M Remove all temporary build, packaging, and testing objects.
	${GOCMD} clean
	rm -rf $(BUILDDIR) rpmbuild/ rpms/ strace-results/ bom/
	rm -f ${COVER_REPORT} cover.xml govulncheck.json
	rm -rf jacamar-ci-v*.tar.xz gitlab-runner-*.tar.xz
	$(MAKE) pav-container-clean

.PHONY: version
version: #M Display current version and Git details.
	@echo Version: ${VERSION}
	@echo Git Commit: ${GITCOMMIT}
	@echo Git Branch: ${GITBRANCH}
	@echo Go Version: ${GOVERSION}
	@echo Built: ${BUILDDATE}

.PHONY: mocks
mocks: #M Rebuild all mock interfaces (requires: https://github.com/uber-go/mock).
	bash ./test/scripts/mocks.bash

.PHONY: help
help:
	@printf "${GREEN}Usage: make [target] ...${RESET}\n\n"
	@printf "${GREEN}Build & Install:${RESET}\n"
	@sed -ne '/@sed/!s/#B //p' $(MAKEFILE_LIST)
	@printf "\n${GREEN}Test:${RESET}\n"
	@sed -ne '/@sed/!s/#T //p' $(MAKEFILE_LIST)
	@printf "\n${GREEN}Package:${RESET}\n"
	@sed -ne '/@sed/!s/#P //p' $(MAKEFILE_LIST)
	@printf "\n${GREEN}Miscellaneous:${RESET}\n"
	@sed -ne '/@sed/!s/#M //p' $(MAKEFILE_LIST)
