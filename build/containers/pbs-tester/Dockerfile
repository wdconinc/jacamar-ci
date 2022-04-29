FROM registry.gitlab.com/ecp-ci/jacamar-ci/centos7-builder:latest

# OpenPBS test container
# https://github.com/openpbs/openpbs/blob/master/INSTALL

RUN   yum install -y \
        # PBS build reqs
        autoconf \
        automake \
        expat-devel \
        gcc \
        gcc-c++ \
        hwloc-devel \
        libedit-devel \
        libical-devel \
        libtool \
        libX11-devel \
        libXext \
        libXft \
        libXt-devel \
        make \
        ncurses-devel \
        openssl-devel \
        perl \
        postgresql-contrib \
        postgresql-devel \
        python3-devel \
        python3-pip \
        rpm-build \
        swig \
        tcl-devel \
        tk-devel \
        # PBS run reqs
        expat \
        libical \
        libedit \
        postgresql-contrib \
        postgresql-server \
        python3 \
        sendmail \
        sudo \
        tcl \
        tk \
        # Misc tools
        vim \
    && yum clean all \
    && useradd -ms /bin/bash pbsadmin \
    && useradd -ms /bin/bash pbsuser \
    && echo "pbsadmin ALL=(ALL) NOPASSWD:ALL" >> /etc/sudoers \
    && mkdir /pbs \
    && chmod 777 /pbs \
    && pip3  install --upgrade pip \
    && pip3 install pyyaml flask pyjwt[crypto]

ARG PBS_VER

USER pbsadmin
WORKDIR /pbs
RUN wget https://github.com/openpbs/openpbs/archive/refs/tags/v${PBS_VER}.tar.gz \
    && tar -xvf v${PBS_VER}.tar.gz \
    && pushd openpbs-${PBS_VER} \
    && ./autogen.sh \
    && ./configure --prefix=/opt/pbs \
    && make \
    && sudo make install \
    && popd / \
    && sudo rm -rf /pbs

USER root
WORKDIR /
ARG PBS_HOSTNAME="buildkitsandbox"
RUN /opt/pbs/libexec/pbs_postinstall \
    && sed -i 's/PBS_START_MOM\=0/PBS_START_MOM\=1/' /etc/pbs.conf \
    && sed -i "s/$(hostname)/${PBS_HOSTNAME}/g" /var/spool/pbs/mom_priv/config \
    && sed -i "s/$(hostname)/${PBS_HOSTNAME}/g" /etc/pbs.conf \
    && sed -i "s/^/#/" /opt/pbs/lib/init.d/limits.* \
    && chmod 4755 /opt/pbs/sbin/pbs_iff /opt/pbs/sbin/pbs_rcp \
    && echo "source /etc/profile.d/pbs.sh" >> /etc/profile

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
    && chmod -R 755 /usr/local/lib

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
    && echo 'export PATH=/go/bin:/usr/local/go/bin:/opt/pbs/bin:$PATH' >> /etc/profile

ENV PATH $GOPATH/bin:/usr/local/go/bin:$PATH
