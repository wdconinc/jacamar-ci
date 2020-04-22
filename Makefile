SHELL := bash
.ONESHELL:
.DELETE_ON_ERROR:
.DEFAULT_GOAL := build
MAKEFLAGS += --warn-undefined-variables
MAKEFLAGS += --no-builtin-rules

PKG = gitlab.com/ecp-ci/hpc-executor
INTERNAL_PKG = ${PKG}/internal

GOCMD ?= go

GITCOMMIT := $(shell git log --pretty=format:'%h' -n 1)
GITBRANCH := $(shell git rev-parse --abbrev-ref HEAD)
GOVERSION := $(shell go version | cut -c12- | awk '{ gsub (" ", "-", $$0); print}')
BUILDDATE := $(shell date -u +"%Y-%m-%dT%T%z")
VERSION ?= $(shell cat VERSION)-pre.${GITCOMMIT}

LDFLAGS = -X ${INTERNAL_PKG}/version.version=${VERSION} \
		  -X ${INTERNAL_PKG}/version.gitCommit=${GITCOMMIT} \
		  -X ${INTERNAL_PKG}/version.gitBranch=${GITBRANCH} \
		  -X ${INTERNAL_PKG}/version.goVersion=${GOVERSION} \
		  -X ${INTERNAL_PKG}/version.buildDate=${BUILDDATE}

BUILDDIR ?= binaries/

ifeq ($(PREFIX),)
	PREFIX := /usr/local
endif
INSTALL_PREFIX := $(if $(DESTDIR),$(DESTDIR)/$(PREFIX),$(PREFIX))

.PHONY: all
all: build install

.PHONY: build
build:
	mkdir -p ${BUILDDIR}
	CGO_ENABLED=0 ${GOCMD} build -ldflags "${LDFLAGS}" -o ${BUILDDIR}/hpc-executor cmd/hpc-executor/main.go
	CGO_ENABLED=1 ${GOCMD} build -ldflags "${LDFLAGS}" -o ${BUILDDIR}/hpc-executor-auth cmd/hpc-executor-auth/main.go

.PHONY: install
install:
	install -d $(INSTALL_PREFIX)/bin
	install -m 755 ${BUILDDIR}hpc-executor $(INSTALL_PREFIX)/bin
	install -m 755 ${BUILDDIR}hpc-executor-auth $(INSTALL_PREFIX)/bin

.PHONY: test-all
test-all:
	test test-quality test-security 

.PHONY: test 
test:
	$(shell ./test/scripts/gotest.bash)

.PHONY: test-quality
test-quality: 
	$(shell ./test/scripts/codequality.sh)

.PHONY: test-security
test-security:
	$(shell ./test/scripts/gosec.bash)

.PHONY: clean
clean:
	${GOCMD} clean
	rm -rf $(BUILDDIR)

.PHONY: version
version:
	@echo Version: ${VERSION}
	@echo Git Commit: ${GITCOMMIT}
	@echo Git Branch: ${GITBRANCH}
	@echo Go Version: ${GOVERSION}
	@echo Built: ${BUILDDATE}
