ARG FLUX_VERSION
FROM docker.io/fluxrm/flux-core:el8-v${FLUX_VERSION}

USER root

ARG PAV_TAG

RUN git clone https://github.com/hpc/pavilion2.git \
    && cd pavilion2 \
        && git checkout ${PAV_TAG} \
        && git submodule update --init --recursive \
        && mv bin/* /usr/local/bin/ \
        && mv lib/* /usr/local/lib/ \
        && mv RELEASE.txt /usr/local/ \
    && cd .. \
    && rm -rf pavilion2 \
    && chmod -R 755 /usr/local/bin \
    && chmod -R 755 /usr/local/lib \
    && pip3 install --upgrade pip \
    && pip3 install pyyaml flask pyjwt[crypto]
