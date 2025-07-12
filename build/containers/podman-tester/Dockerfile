# https://github.com/containers/podman
ARG PODMAN_VERSION
FROM quay.io/podman/stable:v${PODMAN_VERSION}

WORKDIR /

RUN dnf -y update \
    && dnf install -y --setopt=install_weak_deps=False \
        bzip2-devel \
        curl \
        g++ \
        git \
        gpg \
        hostname \
        libffi-devel \
        libseccomp-devel \
        ncurses-devel \
        openssl-devel \
        patch \
        python3-devel \
        python3-pip \
        python3-setuptools \
        readline-devel \
        sqlite-devel \
        which \
        xz-devel \
        zlib-devel \
    && dnf clean all \
    && rm -rf /var/cache/dnf \
    && pip3 install --no-cache-dir flask pyjwt[crypto] pyyaml \
    && mkdir /builds \
    && chmod 777 /builds \
    && useradd -m user

ARG PAV_TAG
RUN git clone --depth=1 https://github.com/hpc/pavilion2.git \
    && pushd pavilion2 \
        && git fetch --depth=1 origin ${PAV_TAG} \
        && git checkout ${PAV_TAG} \
        && git submodule update --init --recursive --depth=1 \
        && mv bin/* /usr/local/bin/ \
        && mv lib/* /usr/local/lib/ \
        && mv RELEASE.txt /usr/local/ \
    && popd \
    && rm -rf pavilion2 \
    && chmod -R 755 /usr/local/bin \
    && chmod -R 755 /usr/local/lib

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

ENV PYTHON_VER="3.11.13"
ENV PYENV_VER="2.6.3"
RUN curl -LO https://github.com/pyenv/pyenv/archive/refs/tags/v${PYENV_VER}.tar.gz \
    && tar -xf v${PYENV_VER}.tar.gz \
    && mv pyenv-${PYENV_VER} ~/.pyenv \
    && rm -f v${PYENV_VER}.tar.gz \
    && cd ~/.pyenv \
    && src/configure \
    && make -C src \
    && echo 'eval "$(~/.pyenv/bin/pyenv init --path)"' >> ~/.bashrc \
    && echo 'eval "$(~/.pyenv/bin/pyenv init -)"' >> ~/.bashrc \
    && bash -c "source ~/.bashrc && ~/.pyenv/bin/pyenv install ${PYTHON_VER} && ~/.pyenv/bin/pyenv global ${PYTHON_VER}" \
    && ~/.pyenv/shims/pip install --no-cache-dir flask pyjwt[crypto] pyyaml

WORKDIR /
