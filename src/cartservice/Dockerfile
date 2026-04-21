# Copyright 2020 Google LLC
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#      http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# syntax=docker/dockerfile:1
# TARGETARCH is arm64 on Apple Silicon / arm64 K8s nodes, amd64 on Intel / typical cloud.
FROM mcr.microsoft.com/dotnet/sdk:6.0-alpine AS builder
ARG TARGETARCH
WORKDIR /app
COPY . .
RUN ARCH="${TARGETARCH:-}" \
 && if [ -z "$ARCH" ]; then \
      case "$(uname -m)" in \
        aarch64) ARCH=arm64 ;; \
        x86_64) ARCH=amd64 ;; \
        *) ARCH=amd64 ;; \
      esac; \
    fi \
 && case "$ARCH" in \
      arm64) RID=linux-musl-arm64 ;; \
      amd64) RID=linux-musl-x64 ;; \
      *)     RID=linux-musl-x64 ;; \
    esac \
 && dotnet restore \
    && dotnet build -c Release \
    && dotnet publish -c Release -r "$RID" --self-contained true -o /cartservice

FROM mcr.microsoft.com/dotnet/runtime-deps:6.0-alpine AS final
ARG TARGETARCH

RUN apk add --no-cache wget ca-certificates \
    && GRPC_HEALTH_PROBE_VERSION=v0.4.24 \
    && ARCH="${TARGETARCH:-}" \
    && if [ -z "$ARCH" ]; then \
         case "$(uname -m)" in \
           aarch64) ARCH=arm64 ;; \
           armv7l) ARCH=arm ;; \
           x86_64) ARCH=amd64 ;; \
           i386|i686) ARCH=386 ;; \
           ppc64le) ARCH=ppc64le ;; \
           s390x) ARCH=s390x ;; \
           *) ARCH=amd64 ;; \
         esac; \
       fi \
    && wget -qO /bin/grpc_health_probe \
       "https://github.com/grpc-ecosystem/grpc-health-probe/releases/download/${GRPC_HEALTH_PROBE_VERSION}/grpc_health_probe-linux-${ARCH}" \
    && chmod +x /bin/grpc_health_probe

WORKDIR /app
COPY --from=builder /cartservice .
ENTRYPOINT ["./cartservice", "start"]
