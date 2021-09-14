.PHONY: release
release: #P Generate release RPM directory/tar locally.
	$(MAKE) clean
	VERSION=${VERSION} JACAMAR_CI_RPM_SPEC=${JACAMAR_CI_RPM_SPEC} bash ./test/scripts/package/rpm.bash release

.PHONY: rpm-container
rpm-container: #P Generate RPM directory/tar via a container.
	VERSION=${VERSION} JACAMAR_CI_RPM_SPEC=${JACAMAR_CI_RPM_SPEC} bash ./test/scripts/package/rpm.bash container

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

############################################################
# Keep Docker commands to support backwards compatability. #
############################################################

.PHONY: rpm-docker
rpm-docker:
	CONTAINER_RUNTIME=docker $(MAKE) rpm-container

.PHONY: rpm-caps-docker
rpm-caps-docker:
	CONTAINER_RUNTIME=docker $(MAKE) rpm-caps-container

.PHONY: rpm-runner-docker
rpm-runner-docker:
	CONTAINER_RUNTIME=docker $(MAKE) rpm-runner-container
