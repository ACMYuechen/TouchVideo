FROM golang:1.26.12-trixie AS development

ENV CGO_ENABLED=0 GOTOOLCHAIN=local
WORKDIR /workspace/backend

RUN go install github.com/zeromicro/go-zero/tools/goctl@v1.11.0

COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN go build -o /usr/local/bin/touchvideo . \
    && go build -o /usr/local/bin/touchvideo-migrate ./cmd/migrate

EXPOSE 8080
CMD ["touchvideo", "-f", "etc/touchvideo-api.yaml"]
