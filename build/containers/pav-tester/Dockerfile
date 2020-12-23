FROM python:3-slim

RUN adduser -q user \
    && adduser -q teser \
    && adduser -q passtest \
    && adduser -q overuser \
    && adduser -q newuser

ARG PAV_SHA="dde1d79072ef8580ec571af4eadb6e6e8009be36"

RUN apt-get update \
    && apt-get install -qy \
        git \
        procps \
        rsyslog \
    && touch /var/log/syslog \
    && git clone -q https://github.com/hpc/pavilion2.git \
    && cd pavilion2 \
        && git checkout ${PAV_SHA} \
        && git submodule update --init --recursive \
        && pip -q install -r requirements.txt \
        && mv bin/* /usr/local/bin/ \
        && mv lib/* /usr/local/lib/ \
    && cd .. \
    && rm -rf pavilion2 \
    && bash -c pav --help

RUN pip install pyyaml flask
