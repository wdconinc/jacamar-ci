FROM centos:7 AS build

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
        rpm-sign \
        rpmlint \
        rpmdevtools \
        wget \
    && yum clean all

ARG GO_VERSION
ARG GO_ARCH
ARG GO_SHA
ARG GO_URL
ENV GOPATH /go

RUN mkdir -p "$GOPATH/"{src,bin} \
    && chmod -R 777 "$GOPATH" \
    && wget -q -O go.tgz "${GO_URL}" \
	&& echo "${GO_SHA} *go.tgz" | sha256sum -c - \
	&& tar -C /usr/local -xzf go.tgz \
	&& rm go.tgz

ENV PATH $GOPATH/bin:/usr/local/go/bin:$PATH
