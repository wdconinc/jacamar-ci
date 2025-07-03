# https://registry.suse.com/repositories
ARG BCI_VERSION
FROM registry.suse.com/bci/bci-base:${BCI_VERSION}

RUN zypper install -y --no-recommends \
        git \
        gzip \
        libseccomp-devel \
        make \
        rpm-build \
        rpmlint \
        tar \
    && zypper clean all \
    && rm -rf /var/cache/zypp/*

ARG GO_VERSION
ARG GO_ARCH
ARG GO_SHA
ARG GO_URL
ENV GOPATH="/go"
ENV PATH="$GOPATH/bin:/usr/local/go/bin:$PATH"

WORKDIR /tmp
ADD ${GO_URL} /tmp/go.tgz

RUN mkdir -p "$GOPATH/"{src,bin} \
    && chmod -R 777 "$GOPATH" \
    && echo "${GO_SHA} *go.tgz" | sha256sum -c - \
    && tar -C /usr/local -xzf go.tgz \
    && rm -f go.tgz

ADD https://github.com/CycloneDX/cyclonedx-gomod/releases/download/v1.4.0/cyclonedx-gomod_1.4.0_linux_amd64.tar.gz /tmp/cyclonedx-gomod.tar.gz

RUN tar -xf cyclonedx-gomod.tar.gz \
    && mv cyclonedx-gomod /usr/bin/cyclonedx-gomod \
    && rm -rf /tmp/*

WORKDIR /
