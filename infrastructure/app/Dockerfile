# App
FROM golang:1.27.5-trixie@sha256:0927a69e8e51ee2a7c8a9eebd81faf0dc9b363f3192a7e84f8c9b41635565f3c AS stage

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
FROM litestream/litestream:0.5.20-scratch@sha256:002a4907c4c9953f632908373a95ecd4f3342d76ab8cbc757e182de632aa77ae AS litestream

# sqldef
FROM sqldef/sqlite3def:3.11.31@sha256:67f7a2a42b199e921e31db46942aea91f6c13a4e92b0d6555eb14c3f6a5be593 AS sqldef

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
