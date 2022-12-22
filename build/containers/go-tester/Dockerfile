ARG GO_TAG
FROM golang:${GO_TAG}

RUN apt-get update \
    && apt-get install -y \
        glibc-source \
        libseccomp-dev \
    && git clone -q https://gitlab.com/ecp-ci/jacamar-ci.git \
    && cd jacamar-ci \
    && go mod download \
    && cd .. \
    && rm -rf jacamar-ci

ARG GOSEC_VERSION
RUN curl -sfL https://raw.githubusercontent.com/securego/gosec/master/install.sh | sh -s -- -b $(go env GOPATH)/bin v${GOSEC_VERSION}

ARG GOLANGCI_VERSION
RUN curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin v${GOLANGCI_VERSION}
