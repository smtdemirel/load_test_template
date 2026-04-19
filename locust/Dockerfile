FROM locustio/locust:latest

USER root

RUN apt-get update && apt-get install -y \
    curl \
    vim \
    iputils-ping \
    net-tools \
    && apt-get clean

USER locust