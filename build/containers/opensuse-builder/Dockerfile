FROM opensuse/leap:15.3

# gcc for cgo & additonal requirements
RUN zypper update -y \
    && zypper install -y \
        gcc \
        gcc-c++ \
        git \
        gzip \
        libseccomp-devel \
        make \
        rpm-build \
        rpmdevtools \
        rpmlint \
        tar \
        wget \
    && zypper clean all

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
