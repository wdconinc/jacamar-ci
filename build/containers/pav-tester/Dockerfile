FROM python:3.11-slim-bullseye AS build

RUN useradd -ms /bin/bash user \
    && useradd -ms /bin/bash tester \
    && useradd -ms /bin/bash passtest \
    && useradd -ms /bin/bash overuser \
    && useradd -ms /bin/bash newuser \
    && useradd -ms /bin/bash sudo_user \
    && useradd -ms /bin/bash jacamar \
    && groupadd ci \
    && usermod -aG ci user

RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        curl \
        g++ \
        gcc \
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
        vim \
        wget \
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/* \
    && echo "sudo_user ALL=(ALL) NOPASSWD:ALL" >> /etc/sudoers \
    && mkdir /builds \
    && chmod 777 /builds \
    && pip install --no-cache-dir flask pyjwt[crypto] pyyaml \
    && ln -s /bin/bash /usr/bin/bash

ARG PAV_TAG
RUN git clone --depth=1 https://github.com/hpc/pavilion2.git \
    && cd pavilion2 \
        && git fetch --depth=1 origin ${PAV_TAG} \
        && git checkout ${PAV_TAG} \
        && git submodule update --init --recursive --depth=1 \
        && pip install --no-cache-dir -r requirements.txt \
        && mv bin/* /usr/local/bin/ \
        && mv lib/* /usr/local/lib/ \
        && mv RELEASE.txt /usr/local \
    && cd .. \
    && rm -rf pavilion2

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

WORKDIR /
