# Self-manage fork for Slurm Docker Container on CentOS7
# Origional: https://github.com/giovtorres/docker-centos7-slurm
# Fork: https://github.com/paulbry/docker-centos7-slurm
FROM registry.gitlab.com/ecp-ci/jacamar-ci/docker-centos7-slurm:20.11.3

RUN useradd -ms /bin/bash user \
    && echo "user ALL=(ALL) NOPASSWD: ALL" >> /etc/sudoers

RUN yum -y -q install https://packages.endpoint.com/rhel/7/os/x86_64/endpoint-repo-1.7-1.x86_64.rpm \
    && yum update -y -q \
    && yum install -y -q \
        git \
        libseccomp-devel \
        rsyslog \
    && yum clean all \
    && touch /var/log/syslog \
    && mkdir /ecp \
    && chmod 777 /ecp

ARG PAV_SHA="60d55280bed2fb060626dea284068fca791fbed4"

RUN python3 -m pip install --upgrade setuptools \
    && git clone https://github.com/hpc/pavilion2.git \
    && cd pavilion2 \
        && git checkout ${PAV_SHA} \
        && git submodule update --init --recursive \
        && python3 -m pip -q install -r requirements.txt \
        && mv bin/* /usr/local/bin/ \
        && mv lib/* /usr/local/lib/ \
        && mv RELEASE.txt /usr/local/ \
    && cd .. \
    && rm -rf pavilion2 \
    && bash -c pav --help

RUN pip install pyyaml flask

WORKDIR /
