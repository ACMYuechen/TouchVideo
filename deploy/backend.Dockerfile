ARG TOUCHVIDEO_TOOLS_IMAGE=tools
FROM golang:1.26.12-trixie@sha256:d4ca7b1da911392371dfaa6475e733b7a6426da36ab8d28ccc7b0899c8191cf9 AS tools

ENV CGO_ENABLED=0 GOTOOLCHAIN=local
WORKDIR /workspace/backend

RUN go install github.com/zeromicro/go-zero/tools/goctl@v1.11.0

FROM ${TOUCHVIDEO_TOOLS_IMAGE} AS development
COPY backend/go.mod backend/go.sum ./
RUN go mod download
RUN sed -i 's|http://deb.debian.org|https://deb.debian.org|g' /etc/apt/sources.list.d/debian.sources \
    && apt-get update && apt-get install -y --no-install-recommends ffmpeg \
    && rm -rf /var/lib/apt/lists/*
COPY backend/ ./
RUN go build -o /usr/local/bin/touchvideo . \
    && go build -o /usr/local/bin/touchvideo-migrate ./cmd/migrate

EXPOSE 8080
CMD ["touchvideo", "-f", "etc/touchvideo-api.yaml"]
