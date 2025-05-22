.PHONY: test
test: #T Run entire Go test suite locally, coverage report generated.
	GOEXPERIMENT=nocoverageredesign ${GOCMD} test -p 1 -coverprofile ${COVER_REPORT} -cover -run Test -tags netgo -timeout 2m -v ./... \
		&& ${GOCMD} tool cover -func=${COVER_REPORT}

.PHONY: test-package
test-package: #T Run Go test targeting specific package (e.g., 'test-package PKG=pkg/configure')
	${GOCMD} test -p 1 -tags netgo -timeout 2m -v ./${PACKAGE}

.PHONY: test-container
test-container: #T Run entire Go test suite using defined container runtime.
	@bash ./test/scripts/test_container.bash test ${PACKAGE}

.PHONY: test-quality
test-quality: #T Go static linting (requires: https://github.com/golangci/golangci-lint).
	golangci-lint --version
	golangci-lint run --timeout="2m0s"

.PHONY: test-security
test-security: #T Go security check (requires: https://github.com/securego/gosec).
	gosec --version
	gosec -exclude-dir=.spack-env -exclude-dir=tools -exclude-dir=test  -exclude-dir=build ./...

.PHONY: test-vuln
test-vuln: #T Go vulnerability check (see for overview: https://go.dev/blog/vuln)
	${GOCMD} install golang.org/x/vuln/cmd/govulncheck@v1.1.3 
	govulncheck ./...

.PHONY: test-fuzz
test-fuzz: #T Run all fuzzing tests.
	${GOCMD} test -run Fuzz -tags fuzz,netgo -timeout 2m -v ./...

.PHONY: check-mod
check-mod: #T Check if modifications to go.sum required during CI/CD.
	${GOCMD} mod tidy
	git diff --exit-code -- go.sum

.PHONY: coverage
coverage: #M Analyze Go coverage profile.
	${GOCMD} tool cover -func=${COVER_REPORT}

TARGET_JOB_ID ?= ""

.PHONY: buildtest-nersc
buildtest-nersc:
	@bash ./test/buildtest/nersc/run.bash ${TARGET_JOB_ID}

RUNNER_VERSION ?= ""

.PHONY: runner-env-startup
runner-env-startup: #T Install and run preferred runner version in a container (defaults to latest nightly build if no version is selected).
	@bash ./test/scripts/runner-env.bash ${RUNNER_VERSION}

############################################################
# Keep Docker commands to support backwards compatability. #
############################################################

.PHONY: test-docker
test-docker:
	CONTAINER_RUNTIME=docker $(MAKE) test-container
