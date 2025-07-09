ci_dir := /builds/ecp-ci/jacamar-ci
tmp_dir := /tmp/jacamar-ci

#
# General workflows
.PHONY: pav-clean
pav-clean: #M Cleanup Pavilion2 working directory.
	@echo "Cleaning Pavilion working directory..."
	@find "${CI_PROJECT_DIR}/test/pavilion/working_dir" -mindepth 1 -not -name '.gitignore' -exec rm -rf {} + || true
	@echo "Clean completed."

.PHONY: pav-setup
pav-setup: #M Setup Pavilion2 locally.
	@echo "Setting up Pavilion2 locally"
	git clone --depth=1 https://github.com/hpc/pavilion2.git
	@cd pavilion2 && \
		git fetch --depth=1 origin "${PAV_TAG}" && \
		git checkout "${PAV_TAG}" && \
		git submodule update --init --recursive --depth=1 && \
		pip install -r requirements.txt
	pip install pyyaml flask 'pyjwt[crypto]'

.PHONY: pav-container-dev
pav-container-dev: #M Startup Pavilion2 container for manual development/testing.
	@echo "Starting Pavilion dev/test container..."
	$(MAKE) pav-clean
	@echo "Image: ${PAVILION_IMG}"
	@${CONTAINER_RUNTIME} run \
		--rm \
		--entrypoint "${tmp_dir}/test/pavilion/run/entrypoint.bash" \
		-v "${ROOT_DIR}:${tmp_dir}:z" \
		-v "${ROOT_DIR}/binaries:/usr/local/sbin" \
		-it "${PAVILION_IMG}" \
		/bin/bash

.PHONY: pav-container-build
pav-container-build: #T Test build application for targeted Pavilion2 testing via a container.
	@echo "Building Jacamar Binaries..."
	@echo "Image: ${BUILD_IMG}"
	@${CONTAINER_RUNTIME} run \
		--rm \
		-v "${ROOT_DIR}:${tmp_dir}:z" \
		-w ${tmp_dir} \
		-t "${BUILD_IMG}" \
		bash -c "make build && make pav-tools"
	@echo "Setting permissions on binaries directory..."
	@chmod -R 755 binaries/

#
# Integration test workflows (containers)
.PHONY: pav-container-auth
pav-container-auth: #T Test jacamar-auth functionality using Pavilion2 via a container.
	@echo "Testing Jacamar Authorization..."
	@echo "Image: ${PAVILION_IMG}"
	$(MAKE) pav-clean
	@${CONTAINER_RUNTIME} run \
		--rm \
		--entrypoint "${tmp_dir}/test/pavilion/run/entrypoint.bash" \
		-v "${ROOT_DIR}:${tmp_dir}:z" \
		-v "${ROOT_DIR}/binaries:/usr/local/sbin" \
		-e "PAV_TARGET=test-auth" \
		-i "${PAVILION_IMG}" \
		bash -c "bash ${tmp_dir}/test/pavilion/run/general.bash"


.PHONY: pav-container-capabilities
pav-container-capabilities: #T Test jacamar-auth with Linux capabilities using Pavilion2 via a container.
	@echo "Testing Capabilities + Setuid Downscoping..."
	@echo "Image: ${PAVILION_IMG}"
	$(MAKE) pav-clean
	@${CONTAINER_RUNTIME} run \
		--rm \
		--entrypoint "${tmp_dir}/test/pavilion/run/entrypoint.bash" \
		-v "${ROOT_DIR}:${tmp_dir}:z" \
		-v "${ROOT_DIR}/binaries:/usr/local/sbin" \
		-e "PAV_TARGET=test-capabilities" \
		-i "${PAVILION_IMG}" \
		bash -c "bash ${tmp_dir}/test/pavilion/run/capabilities.bash"

.PHONY: pav-container-flux
pav-container-flux: #T Testing Flux executor using Pavilion2 via a container.
	@echo "Testing Jacamar + Flux (CLI) Executor..."
	@echo "Image: ${FLUX_IMG}"
	$(MAKE) pav-clean
	@${CONTAINER_RUNTIME} run \
		--rm \
		-v "${ROOT_DIR}:${tmp_dir}:Z" \
		-v "${ROOT_DIR}/binaries:/opt/jacamar/bin" \
		-e "PAV_TARGET=test-flux" \
		-t "${FLUX_IMG}" \
		flux start /bin/bash -c "sudo -E -u root ${tmp_dir}/test/pavilion/run/flux.bash"

.PHONY: pav-container-jacamar
pav-container-jacamar: #T Test jacamar application using Pavilion2 via a container.
	@echo "Testing Jacamar + Shell Executor..."
	@echo "Image: ${PAVILION_IMG}"
	$(MAKE) pav-clean
	@${CONTAINER_RUNTIME} run \
		--rm \
		--entrypoint "${tmp_dir}/test/pavilion/run/entrypoint.bash" \
		-v "${ROOT_DIR}:${tmp_dir}:z" \
		-v "${ROOT_DIR}/binaries:/usr/local/sbin" \
		-e "PAV_TARGET=test-jacamar" \
		-u user \
		-i "${PAVILION_IMG}" \
		bash -c "bash ${tmp_dir}/test/pavilion/run/general.bash"

.PHONY: pav-container-log
pav-container-log: #T Test jacamar-auth logging using Pavilion2 via a container.
	@echo "Testing Jacamar Logging..."
	@echo "Image: ${PAVILION_IMG}"
	$(MAKE) pav-clean
	@${CONTAINER_RUNTIME} run \
		--rm \
		--entrypoint "${tmp_dir}/test/pavilion/run/entrypoint.bash" \
		-v "${ROOT_DIR}:${tmp_dir}:z" \
		-v "${ROOT_DIR}/binaries:/usr/local/sbin" \
		-e "PAV_TARGET=test-log" \
		-i "${PAVILION_IMG}" \
		bash -c "bash ${tmp_dir}/test/pavilion/run/general.bash"

.PHONY: pav-container-pbs
pav-container-pbs: #T Testing PBS executor using Pavilion2 via a container.
	@echo "Testing Jacamar + PBS (CLI) Executor..."
	@echo "Image: ${PBS_IMG}"
	$(MAKE) pav-clean
	@${CONTAINER_RUNTIME} run \
		-h buildkitsandbox \
		--rm \
		--cap-add=SYS_PTRACE \
		--cap-add=CAP_SYS_RESOURCE \
		-v "${ROOT_DIR}:${tmp_dir}:z" \
		-v "${ROOT_DIR}/binaries:/usr/local/sbin" \
		-e "PAV_TARGET=test-pbs" \
		-t "${PBS_IMG}" \
		bash -c "${tmp_dir}/test/pavilion/run/pbs.bash"

.PHONY: pav-container-podman
pav-container-podman: #T Testing Podman RunMechanism using Pavilion2 via a container.
	@echo "Testing Podman RunMechanism + Setuid Downscoping..."
	@echo "Image: ${PODMAN_IMG}"
	$(MAKE) pav-clean
	@${CONTAINER_RUNTIME} run \
		--rm \
		--privileged \
		--entrypoint "${tmp_dir}/test/pavilion/run/entrypoint.bash" \
		-v "${ROOT_DIR}:${tmp_dir}:z" \
		-v "${ROOT_DIR}/binaries:/usr/local/sbin" \
		-e "PAV_TARGET=test-podman" \
		-e "PATH=/go/bin:/usr/local/go/bin:/root/.pyenv/shims:/root/.pyenv/bin:/root/.local/bin:/root/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin" \
		-t "${PODMAN_IMG}" \
		bash -c "${tmp_dir}/test/pavilion/run/general.bash"

.PHONY: pav-container-seccomp
pav-container-seccomp: #T Test seccomp filters using Pavilion2 via a container.
	@echo "Testing Jacamar Seccomp..."
	@echo "Image: ${PAVILION_IMG}"
	$(MAKE) pav-clean
	@${CONTAINER_RUNTIME} run \
		--rm \
		--entrypoint "${tmp_dir}/test/pavilion/run/entrypoint.bash" \
		-v "${ROOT_DIR}:${tmp_dir}:z" \
		-v "${ROOT_DIR}/binaries:/opt/jacamar/bin" \
		-e "PAV_TARGET=test-seccomp" \
		-i "${PAVILION_IMG}" \
		bash -c "bash ${tmp_dir}/test/pavilion/run/general.bash"

.PHONY: pav-container-strace
pav-container-strace: #T Test strace support using Pavilion2 via a container.
	@echo "Testing Jacamar Seccomp..."
	@echo "Image: ${PAVILION_IMG}"
	$(MAKE) pav-clean
	@${CONTAINER_RUNTIME} run \
		--rm \
		--entrypoint "${tmp_dir}/test/pavilion/run/entrypoint.bash" \
		-v "${ROOT_DIR}:${tmp_dir}:z" \
		-v "${ROOT_DIR}/binaries:/usr/local/sbin" \
		-e "PAV_TARGET=test-strace" \
		-i "${PAVILION_IMG}" \
		bash -c "bash ${tmp_dir}/test/pavilion/run/general.bash"
	@pushd "${ROOT_DIR}" > /dev/null; \
		mkdir -p "strace-results"; \
		for i in $$(find "test/pavilion/working_dir" -name "*.strace" -type f); do \
			echo "$$i"; \
			cp "$$i" "strace-results/"; \
		done; \
		popd > /dev/null

.PHONY: pav-container-su
pav-container-su: #T Test jacamar-auth with Linux su(1) using Pavilion2 via a container.
	@echo "Testing Jacamar Authorization + Su Downscoping..."
	@echo "Image: ${PAVILION_IMG}"
	$(MAKE) pav-clean
	@${CONTAINER_RUNTIME} run \
		--rm \
		--entrypoint "${tmp_dir}/test/pavilion/run/entrypoint.bash" \
		-v "${ROOT_DIR}:${tmp_dir}:z" \
		-v "${ROOT_DIR}/binaries:/usr/local/sbin" \
		-e "PAV_TARGET=test-su" \
		-i "${PAVILION_IMG}" \
		bash -c "bash ${tmp_dir}/test/pavilion/run/general.bash"

.PHONY: pav-container-sudo
pav-container-sudo: #T Test jacamar-auth with Linux sudo(8) using Pavilion2 via a container.
	@echo "Testing Jacamar Authorization + Sudo Downscoping..."
	@echo "Image: ${PAVILION_IMG}"
	$(MAKE) pav-clean
	@${CONTAINER_RUNTIME} run \
		--rm \
		--entrypoint "${tmp_dir}/test/pavilion/run/entrypoint.bash" \
		-v "${ROOT_DIR}:${tmp_dir}:z" \
		-v "${ROOT_DIR}/binaries:/usr/local/sbin" \
		-e "PAV_TARGET=test-sudo" \
		-i "${PAVILION_IMG}" \
		bash -c "bash ${tmp_dir}/test/pavilion/run/sudo.bash"


#
# Local system testing
.PHONY: pav-local-slurm
pav-local-slurm: #T Test Slurm executor using Pavilion2 using local resources.
	@echo Testing Slurm Locally w/Jacamar in userspace...
	$(MAKE) pav-clean
	@bash -c "${PAV_CONFIG_DIR}/run/local.bash test-local-slurm"

.PHONY: pav-local-charliecloud
pav-local-charliecloud: #T Test Charliecloud run mechanism using Pavilion2 using local resources.
	@echo Testing Charliecloud Locally w/Jacamar in userspace...
	$(MAKE) pav-clean
	@bash -c "${PAV_CONFIG_DIR}/run/local.bash test-local-charliecloud"
