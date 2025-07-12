ARG FLUX_VERSION
FROM docker.io/fluxrm/flux-core:el9-v${FLUX_VERSION}-amd64

USER root

RUN dnf -y update \
    && dnf install -y --setopt=install_weak_deps=False \
        bzip2-devel \
        g++ \
        gcc \
        git \
        gpg \
        hostname \
        libffi-devel \
        libseccomp-devel \
        ncurses-devel \
        openssl-devel \
        patch \
        readline-devel \
        sqlite-devel \
        which \
        xz-devel \
        zlib-devel \
    && dnf clean all \
    && rm -rf /var/cache/dnf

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

USER fluxuser

ENV PYTHON_VER="3.11.13"
ENV PYENV_VER="2.6.3"

RUN curl -LO https://github.com/pyenv/pyenv/archive/refs/tags/v${PYENV_VER}.tar.gz \
    && tar -xf v${PYENV_VER}.tar.gz \
    && mv pyenv-${PYENV_VER} ~/.pyenv \
    && rm -f v${PYENV_VER}.tar.gz \
    && cd ~/.pyenv \
    && src/configure \
    && make -C src \
    && echo 'eval "$(/home/fluxuser/.pyenv/bin/pyenv init --path)"' >> ~/.bashrc \
    && echo 'eval "$(/home/fluxuser/.pyenv/bin/pyenv init -)"' >> ~/.bashrc \
    && bash -c "source ~/.bashrc && /home/fluxuser/.pyenv/bin/pyenv install ${PYTHON_VER} && /home/fluxuser/.pyenv/bin/pyenv global ${PYTHON_VER}" \
    && ~/.pyenv/shims/pip install --no-cache-dir flask pyjwt[crypto] pyyaml
