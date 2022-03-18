GO_VERSION ?= 1.17.5
GO_ARCH ?= amd64
GO_SHA ?= bd78114b0d441b029c8fe0341f4910370925a4d270a6a590668840675b0c653e
GO_URL ?= https://golang.org/dl/go${GO_VERSION}.linux-${GO_ARCH}.tar.gz

PAV_TAG ?= 60d55280bed2fb060626dea284068fca791fbed4
SLURM_VERSION ?= 20.11.3
PBS_VERSION ?= 20.0.1

CI_REGISTRY=registry.gitlab.com/ecp-ci/jacamar-ci
export BUILD_IMG=${CI_REGISTRY}/centos7-builder:${GO_VERSION}
export PAVILION_IMG=${CI_REGISTRY}/pav-tester:${GO_VERSION}
export SLURM_IMG=${CI_REGISTRY}/slurm-tester:${SLURM_VERSION}
export PBS_IMG=${CI_REGISTRY}/pbs-tester:${PBS_VERSION}
export GO_IMG=${CI_REGISTRY}/go-tester:${GO_VERSION}

ci_dir=/builds/ecp-ci/jacamar-ci

#
# build/containers/centos7-builder
.PHONY: build-centos7-builder
build-centos7-builder:
	${CONTAINER_RUNTIME} build \
		--build-arg GO_VERSION=${GO_VERSION} \
		--build-arg GO_ARCH=${GO_ARCH} \
		--build-arg GO_SHA=${GO_SHA} \
		--build-arg GO_URL=${GO_URL} \
		-t ${CI_REGISTRY}/centos7-builder:${GO_VERSION} \
		build/containers/centos7-builder

.PHONY: push-centos7-builder
push-centos7-builder:
	${CONTAINER_RUNTIME} push ${CI_REGISTRY}/centos7-builder:${GO_VERSION}

.PHONY: latest-centos7-builder
latest-centos7-builder:
	${CONTAINER_RUNTIME} tag \
		${CI_REGISTRY}/centos7-builder:${GO_VERSION} \
		${CI_REGISTRY}/centos7-builder:latest
	${CONTAINER_RUNTIME} push ${CI_REGISTRY}/centos7-builder:latest

.PHONY: run-centos7-builder
run-centos7-builder:
	${CONTAINER_RUNTIME} run \
		--rm -v ${ROOT_DIR}:${ci_dir} \
		-e "CI_PROJECT_DIR=${ci_dir}" \
		-w ${ci_dir}  \
		-it ${CI_REGISTRY}/centos7-builder:${GO_VERSION} /bin/bash


#
# build/containers/fedora-builder
.PHONY: build-fedora-builder
build-fedora-builder:
	${CONTAINER_RUNTIME} build \
		--build-arg GO_VERSION=${GO_VERSION} \
		--build-arg GO_ARCH=${GO_ARCH} \
		--build-arg GO_SHA=${GO_SHA} \
		--build-arg GO_URL=${GO_URL} \
		-t ${CI_REGISTRY}/fedora-builder:${GO_VERSION} \
		build/containers/fedora-builder

.PHONY: push-fedora-builder
push-fedora-builder:
	${CONTAINER_RUNTIME} push ${CI_REGISTRY}/fedora-builder:${GO_VERSION}

.PHONY: latest-fedora-builder
latest-fedora-builder:
	${CONTAINER_RUNTIME} tag \
		${CI_REGISTRY}/fedora-builder:${GO_VERSION} \
		${CI_REGISTRY}/fedora-builder:latest
	${CONTAINER_RUNTIME} push ${CI_REGISTRY}/fedora-builder:latest

.PHONY: run-fedora-builder
run-fedora-builder:
	${CONTAINER_RUNTIME} run \
		--rm -v ${ROOT_DIR}:${ci_dir} \
		-e "CI_PROJECT_DIR=${ci_dir}" \
		-w ${ci_dir}  \
		-it ${CI_REGISTRY}/fedora-builder:${GO_VERSION} /bin/bash


#
# build/containers/go-tester
.PHONY: build-go-tester
build-go-tester:
	${CONTAINER_RUNTIME} build \
		--build-arg GO_TAG=${GO_VERSION} \
		-t ${CI_REGISTRY}/go-tester:${GO_VERSION} \
		build/containers/go-tester

.PHONY: push-go-tester
push-go-tester:
	${CONTAINER_RUNTIME} push ${CI_REGISTRY}/go-tester:${GO_VERSION}

.PHONY: latest-go-tester
latest-go-tester:
	${CONTAINER_RUNTIME} tag \
		${CI_REGISTRY}/go-tester:${GO_VERSION} \
		${CI_REGISTRY}/go-tester:latest
	${CONTAINER_RUNTIME} push ${CI_REGISTRY}/go-tester:latest

.PHONY: run-go-tester
run-go-tester:
	${CONTAINER_RUNTIME} run \
		--rm -v ${ROOT_DIR}:${ci_dir} \
		-e "CI_PROJECT_DIR=${ci_dir}" \
		-w ${ci_dir}  \
		-it ${CI_REGISTRY}/go-tester:${GO_VERSION} /bin/bash


#
# build/containers/opensuse-builder
.PHONY: build-opensuse-builder
build-opensuse-builder:
	${CONTAINER_RUNTIME} build \
		--build-arg GO_VERSION=${GO_VERSION} \
		--build-arg GO_ARCH=${GO_ARCH} \
		--build-arg GO_SHA=${GO_SHA} \
		--build-arg GO_URL=${GO_URL} \
		-t ${CI_REGISTRY}/opensuse-builder:${GO_VERSION} \
		build/containers/opensuse-builder

.PHONY: push-opensuse-builder
push-opensuse-builder:
	${CONTAINER_RUNTIME} push ${CI_REGISTRY}/opensuse-builder:${GO_VERSION}

.PHONY: latest-opensuse-builder
latest-opensuse-builder:
	${CONTAINER_RUNTIME} tag \
		${CI_REGISTRY}/opensuse-builder:${GO_VERSION} \
		${CI_REGISTRY}/opensuse-builder:latest
	${CONTAINER_RUNTIME} push ${CI_REGISTRY}/opensuse-builder:latest

.PHONY: run-opensuse-builder
run-opensuse-builder:
	${CONTAINER_RUNTIME} run \
		--rm -v ${ROOT_DIR}:${ci_dir} \
		-e "CI_PROJECT_DIR=${ci_dir}" \
		-w ${ci_dir}  \
		-it ${CI_REGISTRY}/opensuse-builder:${GO_VERSION} /bin/bash


#
# build/containers/pbs-tester
.PHONY: build-pbs-tester
build-pbs-tester:
	${CONTAINER_RUNTIME} build \
		--build-arg PBS_VER=${PBS_VERSION} \
		--build-arg PAV_TAG=${PAV_TAG} \
		--build-arg GO_VERSION=${GO_VERSION} \
		--build-arg GO_ARCH=${GO_ARCH} \
		--build-arg GO_SHA=${GO_SHA} \
		--build-arg GO_URL=${GO_URL} \
		-t ${PBS_IMG} \
		build/containers/pbs-tester

.PHONY: push-pbs-tester
push-pbs-tester:
	${CONTAINER_RUNTIME} push ${PBS_IMG}

.PHONY: latest-pbs-tester
latest-pbs-tester:
	${CONTAINER_RUNTIME} tag \
		${CI_REGISTRY}/pbs-tester:${PBS_VERSION} \
		${CI_REGISTRY}/pbs-tester:latest
	${CONTAINER_RUNTIME} push ${CI_REGISTRY}/pbs-tester:latest

.PHONY: run-pbs-tester
run-pbs-tester:
	${CONTAINER_RUNTIME} run -h buildkitsandbox \
		--rm -v ${ROOT_DIR}:${ci_dir} \
		-e "CI_PROJECT_DIR=${ci_dir}" \
		-w ${ci_dir} \
		-it ${PBS_IMG}

#
# build/containers/pav-tester
.PHONY: build-pav-tester
build-pav-tester:
	${CONTAINER_RUNTIME} build \
		--build-arg GO_VERSION=${GO_VERSION} \
		--build-arg GO_ARCH=${GO_ARCH} \
		--build-arg GO_SHA=${GO_SHA} \
		--build-arg GO_URL=${GO_URL} \
		--build-arg PAV_TAG=${PAV_TAG} \
		-t ${CI_REGISTRY}/pav-tester:${GO_VERSION} \
		build/containers/pav-tester

.PHONY: push-pav-tester
push-pav-tester:
	${CONTAINER_RUNTIME} push ${CI_REGISTRY}/pav-tester:${GO_VERSION}

.PHONY: latest-pav-tester
latest-pav-tester:
	${CONTAINER_RUNTIME} tag \
		${CI_REGISTRY}/pav-tester:${GO_VERSION} \
		${CI_REGISTRY}/pav-tester:latest
	${CONTAINER_RUNTIME} push ${CI_REGISTRY}/pav-tester:latest

.PHONY: run-pav-tester
run-pav-tester:
	${CONTAINER_RUNTIME} run \
		--rm -v ${ROOT_DIR}:${ci_dir} \
		-e "CI_PROJECT_DIR=${ci_dir}" \
		-w ${ci_dir}  \
		-it ${CI_REGISTRY}/pav-tester:${GO_VERSION} /bin/bash

#
# build/containers/slurm-tester
.PHONY: build-slurm-tester
build-slurm-tester:
	${CONTAINER_RUNTIME} build \
		--build-arg PAV_TAG=${PAV_TAG} \
		--build-arg GO_VERSION=${GO_VERSION} \
		--build-arg GO_ARCH=${GO_ARCH} \
		--build-arg GO_SHA=${GO_SHA} \
		--build-arg GO_URL=${GO_URL} \
		-t ${CI_REGISTRY}/slurm-tester:${SLURM_VERSION} \
		build/containers/slurm-tester

.PHONY: push-slurm-tester
push-slurm-tester:
	${CONTAINER_RUNTIME} push ${CI_REGISTRY}/slurm-tester:${SLURM_VERSION}

.PHONY: latest-slurm-tester
latest-slurm-tester:
	${CONTAINER_RUNTIME} tag \
		${CI_REGISTRY}/slurm-tester:${SLURM_VERSION} \
		${CI_REGISTRY}/slurm-tester:latest
	${CONTAINER_RUNTIME} push ${CI_REGISTRY}/slurm-tester:latest

.PHONY: run-slurm-tester
run-slurm-tester:
	${CONTAINER_RUNTIME} run -h ernie \
		--rm -v ${ROOT_DIR}:${ci_dir} \
		-e "CI_PROJECT_DIR=${ci_dir}" \
		-w ${ci_dir}  \
		-it ${CI_REGISTRY}/slurm-tester:${SLURM_VERSION}
