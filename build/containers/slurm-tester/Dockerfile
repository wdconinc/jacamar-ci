# Self-manage fork for Slurm Docker Container on CentOS7
# Origional: https://github.com/giovtorres/docker-centos7-slurm
# Fork: https://github.com/paulbry/docker-centos7-slurm
FROM registry.gitlab.com/ecp-ci/jacamar-ci/docker-centos7-slurm:20.11.3 as build

RUN useradd -ms /bin/bash user \
    && echo "user ALL=(ALL) NOPASSWD: ALL" >> /etc/sudoers

RUN yum update -y -q \
    && yum install -y -q \
        curl-devel \
        gettext-devel \
        libseccomp-devel \
        perl-CPAN \
        rsyslog \
    && yum remove -y git \
    && yum clean all \
    && touch /var/log/syslog \
    && mkdir /ecp \
    && chmod 777 /ecp \
    && pip3  install --upgrade pip \
    && pip3 install pyyaml flask pyjwt[crypto]

ARG GIT_SHA="fc4eb5ecb9299db91cdd156c06cdeb41833f53adc5631ddf8c0cb13eaa2911c1"
ARG GIT_VER="2.34.1"
RUN wget https://mirrors.edge.kernel.org/pub/software/scm/git/git-${GIT_VER}.tar.gz \
    && echo "${GIT_SHA} git-${GIT_VER}.tar.gz" | sha256sum -c - \
    && tar -xf git-${GIT_VER}.tar.gz \
    && pushd git-${GIT_VER}/ \
    && make configure \
    && ./configure --prefix=/usr/local \
    && make all \
    && make install \
    && popd \
    && rm -rf git-${GIT_VER}*

FROM scratch
COPY --from=build / /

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

ENV PATH "$GOPATH/bin:/usr/local/go/bin:/usr/sbin:/usr/bin:/sbin:/bin:/usr/local/bin"
ENV LD_LIBRARY_PATH "/usr/lib:/usr/lib64:/usr/local/lib:/usr/local/lib64"
VOLUME ["/var/lib/mysql", "/var/lib/slurmd", "/var/spool/slurmd", "/var/log/slurm"]

ENTRYPOINT ["/sbin/tini", "--", "/usr/local/bin/docker-entrypoint.sh"]
CMD ["/bin/bash"]
