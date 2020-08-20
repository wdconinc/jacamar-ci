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
ARG GO_VERSION="1.14.6"
ARG GO_ARCH="amd64"
ARG GO_SHA="5c566ddc2e0bcfc25c26a5dc44a440fcc0177f7350c1f01952b34d5989a0d287"
ARG GO_URL="https://golang.org/dl/go${GO_VERSION}.linux-${GO_ARCH}.tar.gz"

ENV GOPATH /go

RUN wget -q -O go.tgz "${GO_URL}" && \
	echo "${GO_SHA} *go.tgz" | sha256sum -c - && \
	tar -C /usr/local -xzf go.tgz && \
	rm go.tgz && \
	mkdir -p "$GOPATH/src" "$GOPATH/bin" && \
	chmod -R 777 "$GOPATH"

ENV PATH $GOPATH/bin:/usr/local/go/bin:$PATH
