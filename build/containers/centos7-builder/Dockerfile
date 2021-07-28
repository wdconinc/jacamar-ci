FROM centos:7

# gcc for cgo & additonal requirements
RUN yum update -y \
    && yum install -y \
        gcc \
        gcc-c++ \
        git \
        libseccomp-devel \
        make \
        python3 \
        python3-pip \
        rpm-build \
        rpmlint \
        rpmdevtools \
        wget \
    && yum clean all

# https://golang.org/dl/
ARG GO_VERSION="1.16.6"
ARG GO_ARCH="amd64"
ARG GO_SHA="be333ef18b3016e9d7cb7b1ff1fdb0cac800ca0be4cf2290fe613b3d069dfe0d"
ARG GO_URL="https://golang.org/dl/go${GO_VERSION}.linux-${GO_ARCH}.tar.gz"

ENV GOPATH /go

RUN wget -q -O go.tgz "${GO_URL}" && \
	echo "${GO_SHA} *go.tgz" | sha256sum -c - && \
	tar -C /usr/local -xzf go.tgz && \
	rm go.tgz && \
	mkdir -p "$GOPATH/src" "$GOPATH/bin" && \
	chmod -R 777 "$GOPATH"

ENV PATH $GOPATH/bin:/usr/local/go/bin:$PATH
