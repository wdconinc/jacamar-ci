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
