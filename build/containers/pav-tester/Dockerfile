FROM python:3-slim

RUN apt-get update && apt-get install -qy git && \
    git clone -q https://github.com/hpc/pavilion2.git && \
    cd pavilion2 && \
        git checkout v2.1.2 && \
        git submodule update --init --recursive && \
        pip -q install -r requirements.txt && \
        mv bin/* /usr/local/bin/ && \
        mv lib/* /usr/local/lib/ && \
    cd .. && \
    rm -rf pavilion2 && \
    bash -c pav --help && \
    adduser -q user && adduser -q teser
