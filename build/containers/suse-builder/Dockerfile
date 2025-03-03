# https://registry.suse.com/repositories
ARG BCI_VERSION
FROM registry.suse.com/bci/bci-base:${BCI_VERSION}

RUN zypper install -y \
        git \
        gzip \
        libseccomp-devel \
        make \
        rpm-build \
        rpmlint \
        tar \
    && zypper clean all

ARG GO_VERSION
ARG GO_ARCH
ARG GO_SHA
ARG GO_URL
ENV GOPATH /go

RUN mkdir -p "$GOPATH/"{src,bin} \
    && chmod -R 777 "$GOPATH" \
    && curl -s -L -o go.tgz "${GO_URL}" \
	&& echo "${GO_SHA} *go.tgz" | sha256sum -c - \
	&& tar -C /usr/local -xzf go.tgz \
	&& rm go.tgz

ENV PATH $GOPATH/bin:/usr/local/go/bin:$PATH
