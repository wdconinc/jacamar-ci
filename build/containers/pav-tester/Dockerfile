FROM python:3-slim

RUN adduser -q user \
    && adduser -q tester \
    && adduser -q passtest \
    && adduser -q overuser \
    && adduser -q newuser \
    && adduser -q sudo_user \
    && adduser -q jacamar \
    && groupadd ci \
    && usermod -aG ci user

ARG PAV_SHA="60d55280bed2fb060626dea284068fca791fbed4"

RUN apt-get update \
    && apt-get install -qy \
        gcc \
        git \
        libcap2-bin \
        libseccomp-dev \
        make \
        procps \
        sudo \
        rsync \
        rsyslog \
        wget \
    && echo "sudo_user ALL=(ALL) NOPASSWD:ALL" >> /etc/sudoers \
    && touch /var/log/syslog \
    && git clone -q https://github.com/hpc/pavilion2.git \
    && cd pavilion2 \
        && git checkout ${PAV_SHA} \
        && git submodule update --init --recursive \
        && pip -q install -r requirements.txt \
        && mv bin/* /usr/local/bin/ \
        && mv lib/* /usr/local/lib/ \
        && mv RELEASE.txt /usr/local/ \
    && cd .. \
    && rm -rf pavilion2 \
    && pip install pyyaml flask

# https://golang.org/dl/
ARG GO_VERSION="1.16.6"
ARG GO_ARCH="amd64"
ARG GO_SHA="be333ef18b3016e9d7cb7b1ff1fdb0cac800ca0be4cf2290fe613b3d069dfe0d"
ARG GO_URL="https://golang.org/dl/go${GO_VERSION}.linux-${GO_ARCH}.tar.gz"

ENV GOPATH /go

RUN wget -q -O go.tgz "${GO_URL}" \
	&& echo "${GO_SHA} *go.tgz" | sha256sum -c - \
	&& tar -C /usr/local -xzf go.tgz \
	&& rm go.tgz \
	&& mkdir -p "$GOPATH/src" "$GOPATH/bin" \
	&& chmod -R 777 "$GOPATH" \
    && mkdir /builds \
    && chmod 777 /builds

ENV PATH $GOPATH/bin:/usr/local/go/bin:$PATH
