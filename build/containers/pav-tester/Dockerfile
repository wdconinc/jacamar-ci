FROM python:3.9-slim-bullseye AS build

RUN useradd -ms /bin/bash user \
    && useradd -ms /bin/bash tester \
    && useradd -ms /bin/bash passtest \
    && useradd -ms /bin/bash overuser \
    && useradd -ms /bin/bash newuser \
    && useradd -ms /bin/bash sudo_user \
    && useradd -ms /bin/bash jacamar \
    && groupadd ci \
    && usermod -aG ci user

ARG PAV_TAG

RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        curl \
        gcc \
        g++ \
        git \
        libcap2-bin \
        libseccomp-dev \
        make \
        pkg-config \
        procps \
        rsync \
        rsyslog \
        strace \
        sudo \
        wget \
        vim \
    && apt-get clean \
    && echo "sudo_user ALL=(ALL) NOPASSWD:ALL" >> /etc/sudoers \
    && touch /var/log/syslog \
    && git clone -q https://github.com/hpc/pavilion2.git \
    && cd pavilion2 \
        && git checkout ${PAV_TAG} \
        && git submodule update --init --recursive \
        && pip -q install -r requirements.txt \
        && mv bin/* /usr/local/bin/ \
        && mv lib/* /usr/local/lib/ \
        && mv RELEASE.txt /usr/local/ \
    && cd .. \
    && rm -rf pavilion2 \
    && pip install pyyaml flask pyjwt[crypto]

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
	&& rm go.tgz \
    && mkdir /builds \
    && chmod 777 /builds

FROM python:3.9-slim-bullseye

COPY --from=build / /

ENV GOPATH /go
ENV PATH $GOPATH/bin:/usr/local/go/bin:$PATH
