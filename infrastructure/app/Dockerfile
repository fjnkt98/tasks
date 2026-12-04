# App
FROM golang:1.27.4-trixie@sha256:430985542100b871e108ccc00e8dcc5eef08ca14ee5825e98ebf563d8ffec4ee AS stage

ARG TARGETARCH

WORKDIR /app

COPY go.mod /app/go.mod
COPY go.sum /app/go.sum
RUN go mod download

COPY cmd/ /app/cmd/
COPY internal/ /app/internal/

COPY internal/schema/schema.sql /app/schema.sql

ENV CGO_ENABLED=1
RUN go build -o /app/app ./cmd/tasks

# Litestream
FROM litestream/litestream:0.5.18-scratch@sha256:0ba1cdbb2d0be8876e27b1e646dc031309b7e3928e0ed91503ebaa73ff7e2c5d AS litestream

# sqldef
FROM sqldef/sqlite3def:3.11.30@sha256:87110de34d00e9bb7d607656f4bd0afe27890696755a721a5037c079ff86c6c7 AS sqldef

# Main
FROM debian:trixie-20261123-slim@sha256:8aa5a7bf5a1955bddbe7d74fcdd0b91ab30e74362a8b73af672b0481b35b44a0

WORKDIR /app

RUN ln -sf /usr/share/zoneinfo/Asia/Tokyo /etc/localtime
ENV TZ="Asia/Tokyo"

COPY --from=stage /app/app /app/app
COPY --from=litestream /usr/local/bin/litestream /usr/local/bin/litestream
COPY --from=sqldef /usr/local/bin/sqldef /usr/local/bin/sqlite3def
COPY --from=stage /app/schema.sql /app/schema.sql

COPY infrastructure/app/litestream.yaml /etc/litestream.yaml
COPY --chmod=755 infrastructure/app/run.sh /app/run.sh

CMD ["/app/run.sh"]
