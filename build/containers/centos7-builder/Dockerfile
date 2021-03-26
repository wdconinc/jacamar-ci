FROM centos:7

# gcc for cgo & additonal requirements
RUN yum update -y \
    && yum install -y \
        gcc \
        gcc-c++ \
        libseccomp-devel \
        make \
        wget \
        git \
        rpm-build \
        rpmlint \
        rpmdevtools \
    && yum clean all

# https://golang.org/dl/
ARG GO_VERSION="1.16"
ARG GO_ARCH="amd64"
ARG GO_SHA="013a489ebb3e24ef3d915abe5b94c3286c070dfe0818d5bca8108f1d6e8440d2"
ARG GO_URL="https://golang.org/dl/go${GO_VERSION}.linux-${GO_ARCH}.tar.gz"

ENV GOPATH /go

RUN wget -q -O go.tgz "${GO_URL}" && \
	echo "${GO_SHA} *go.tgz" | sha256sum -c - && \
	tar -C /usr/local -xzf go.tgz && \
	rm go.tgz && \
	mkdir -p "$GOPATH/src" "$GOPATH/bin" && \
	chmod -R 777 "$GOPATH"

ENV PATH $GOPATH/bin:/usr/local/go/bin:$PATH
