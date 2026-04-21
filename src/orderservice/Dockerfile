# syntax=docker/dockerfile:1
FROM golang:1.25-alpine AS builder
RUN apk add --no-cache ca-certificates git

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /orderservice .

FROM alpine AS release
RUN apk add --no-cache ca-certificates wget
ARG TARGETARCH
RUN ARCH="${TARGETARCH:-amd64}" && GRPC_HEALTH_PROBE_VERSION=v0.4.24 && \
    wget -qO/bin/grpc_health_probe "https://github.com/grpc-ecosystem/grpc-health-probe/releases/download/${GRPC_HEALTH_PROBE_VERSION}/grpc_health_probe-linux-${ARCH}" && \
    chmod +x /bin/grpc_health_probe
COPY --from=builder /orderservice /orderservice
ENV PORT=5250
EXPOSE 5250
ENTRYPOINT ["/orderservice"]
