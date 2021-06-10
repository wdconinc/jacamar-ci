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
ARG GO_VERSION="1.16.5"
ARG GO_ARCH="amd64"
ARG GO_SHA="b12c23023b68de22f74c0524f10b753e7b08b1504cb7e417eccebdd3fae49061"
ARG GO_URL="https://golang.org/dl/go${GO_VERSION}.linux-${GO_ARCH}.tar.gz"

ENV GOPATH /go

RUN wget -q -O go.tgz "${GO_URL}" && \
	echo "${GO_SHA} *go.tgz" | sha256sum -c - && \
	tar -C /usr/local -xzf go.tgz && \
	rm go.tgz && \
	mkdir -p "$GOPATH/src" "$GOPATH/bin" && \
	chmod -R 777 "$GOPATH"

ENV PATH $GOPATH/bin:/usr/local/go/bin:$PATH
