RPMBUILD_DIR ?= "${HOME}"
CAPABILITIES_USER ?= "gitlab-runner"

ci_dir="/builds/ecp-ci/jacamar-ci"

.PHONY: release
release: #P Generate release RPM directory/tar locally.
	$(MAKE) rpmdev-setup
	VERSION=${VERSION} RPMBUILD_DIR=${RPMBUILD_DIR} \
		bash ./test/scripts/package/rpm-std.bash

.PHONY: release-caps
release-caps: #P Generate release RPM directory/tar locally for official runner deployments with capabilities.
	$(MAKE) rpmdev-setup
	VERSION=${VERSION} RPMBUILD_DIR=${RPMBUILD_DIR} CAPABILITIES_USER=${CAPABILITIES_USER} \
		bash ./test/scripts/package/rpm-caps.bash

.PHONY: rpmdev-setup
rpmdev-setup:
	$(MAKE) clean
	mkdir -p ${RPMBUILD_DIR}/rpmbuild/{BUILD,RPMS,SOURCES,SPECS,SRPMS}
	mkdir -p ${CI_PROJECT_DIR}/rpms

.PHONY: spack-ci
spack-ci: #P Test Spack packages during CI workflow only.
	@bash ./test/scripts/package/spack-ci.bash

.PHONY: rpm-container
rpm-container: #P Generate RPM directory/tar via a container.
	echo "Running RPM Build in ${CONTAINER_RUNTIME}..."
	${CONTAINER_RUNTIME} run \
		--rm \
		-v "${CI_PROJECT_DIR}:${ci_dir}:z" \
		-e "CI_PROJECT_DIR=${ci_dir}" \
		-e "CI_PROJECT_NAME=${CI_PROJECT_NAME}" \
		-w ${ci_dir} \
		-t ${BUILD_IMG} \
		bash -c "make release"

.PHONY: rpm-caps-container
rpm-caps-container: #P Generate RPM directory/tar via a container for official runner deployments with capabilities.
	echo "Running RPM Caps Build in ${CONTAINER_RUNTIME}..."
	${CONTAINER_RUNTIME} run \
		--rm \
		-v "${CI_PROJECT_DIR}:${ci_dir}:z" \
		-e "CI_PROJECT_DIR=${ci_dir}" \
		-e "CI_PROJECT_NAME=${CI_PROJECT_NAME}" \
		-e "JACAMAR_CI_RPM_SPEC=${JACAMAR_CI_RPM_SPEC}" \
		-e "CAPABILITIES_USER=${CAPABILITIES_USER}" \
		-w ${ci_dir} \
		-t ${BUILD_IMG} \
		bash -c "make release-caps"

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

############################################################
# Keep Docker commands to support backwards compatability. #
############################################################

.PHONY: rpm-docker
rpm-docker:
	CONTAINER_RUNTIME=docker $(MAKE) rpm-container

.PHONY: rpm-caps-docker
rpm-caps-docker:
	CONTAINER_RUNTIME=docker $(MAKE) rpm-caps-container
