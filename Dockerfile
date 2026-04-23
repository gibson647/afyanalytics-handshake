FROM --platform=linux/amd64 debian:stable-slim

RUN apt-get update && apt-get install -y ca-certificates

WORKDIR /app

RUN mkdir -p /app/data

ADD afya-handshake /usr/bin/afya-handshake
COPY sql /app/sql
COPY scripts /app/scripts

EXPOSE 8080

CMD ["afya-handshake"]
