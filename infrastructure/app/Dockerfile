# App
FROM golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50 AS stage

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
FROM litestream/litestream:0.5.21-scratch@sha256:1d27972093a7f6c0f2ca2f0af051b22520f8dcc7322cc84014776a3d0cdb9575 AS litestream

# sqldef
FROM sqldef/sqlite3def:3.12.0@sha256:e61be169d5bf3ca7ea80640769aa2111d93f4163b8b0dd3e060a9bfe0b9d87de AS sqldef

# Main
FROM debian:trixie-20261218-slim@sha256:faa19aad47c2bab02ff384beff2e98af8a452d6a089015a639b502e123d48979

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
