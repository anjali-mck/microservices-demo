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
FROM eclipse-temurin:8-jdk-jammy AS builder

WORKDIR /app

COPY ["build.gradle", "gradlew", "./"]
COPY gradle gradle
RUN chmod +x gradlew
RUN ./gradlew downloadRepos

COPY . .
RUN chmod +x gradlew
RUN ./gradlew installDist

FROM eclipse-temurin:8-jre-jammy

RUN apt-get -y update && apt-get install -qqy \
    wget \
    && rm -rf /var/lib/apt/lists/*

ARG TARGETARCH
# Cloud Profiler native agent in the default tarball targets amd64. Skip download on arm64 and strip -agentpath from launch scripts.
RUN mkdir -p /opt/cprof && \
    if [ "${TARGETARCH:-amd64}" = "amd64" ]; then \
      wget -q -O- https://storage.googleapis.com/cloud-profiler/java/latest/profiler_java_agent.tar.gz \
        | tar xzv -C /opt/cprof; \
    else \
      echo "Profiler agent not bundled for ${TARGETARCH}; run without -agentpath or use a Cloud Profiler build for this arch." > /opt/cprof/README; \
    fi

RUN ARCH="${TARGETARCH:-amd64}" && GRPC_HEALTH_PROBE_VERSION=v0.4.24 && \
    wget -qO/bin/grpc_health_probe "https://github.com/grpc-ecosystem/grpc-health-probe/releases/download/${GRPC_HEALTH_PROBE_VERSION}/grpc_health_probe-linux-${ARCH}" && \
    chmod +x /bin/grpc_health_probe

WORKDIR /app
COPY --from=builder /app .

# Remove profiler JNI preload on non-amd64 so the JVM starts without a mismatched .so
RUN if [ "${TARGETARCH:-amd64}" != "amd64" ]; then \
      for f in /app/build/install/hipstershop/bin/AdService /app/build/install/hipstershop/bin/AdServiceClient; do \
        sed -i '/profiler_java_agent/d' "$f"; \
      done; \
    fi

EXPOSE 9555
ENTRYPOINT ["/app/build/install/hipstershop/bin/AdService"]
