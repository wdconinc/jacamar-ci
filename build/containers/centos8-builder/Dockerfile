FROM centos:8

# gcc for cgo & additonal requirements
RUN yum update -y \
    && yum install -y \
        gcc \
        gcc-c++ \
        make \
        wget \
        git \
        rpm-build \
        rpmlint \
        rpmdevtools \
    && yum clean all

# https://golang.org/dl/
ARG GO_VERSION="1.14.4"
ARG GO_ARCH="amd64"
ARG GO_SHA="aed845e4185a0b2a3c3d5e1d0a35491702c55889192bb9c30e67a3de6849c067"
ARG GO_URL="https://golang.org/dl/go${GO_VERSION}.linux-${GO_ARCH}.tar.gz"

ENV GOPATH /go

RUN wget -q -O go.tgz "${GO_URL}" && \
	echo "${GO_SHA} *go.tgz" | sha256sum -c - && \
	tar -C /usr/local -xzf go.tgz && \
	rm go.tgz && \
	mkdir -p "$GOPATH/src" "$GOPATH/bin" && \
	chmod -R 777 "$GOPATH"

ENV PATH $GOPATH/bin:/usr/local/go/bin:$PATH
