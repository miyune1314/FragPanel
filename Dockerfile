FROM --platform=$BUILDPLATFORM node:22-bookworm-slim AS frontend
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.24-bookworm AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
RUN rm -rf internal/webui/dist && mkdir -p internal/webui/dist
COPY --from=frontend /src/web/dist/ ./internal/webui/dist/
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags "-s -w" -o /out/fragpanel ./cmd/fragpanel

FROM debian:bookworm-slim AS runtime
ARG TARGETARCH
RUN if [ "$TARGETARCH" = "amd64" ]; then dpkg --add-architecture i386; fi \
    && apt-get update \
    && if [ "$TARGETARCH" = "amd64" ]; then \
        apt-get install -y --no-install-recommends ca-certificates lib32gcc-s1 lib32stdc++6 libicu-dev; \
    else \
        apt-get install -y --no-install-recommends ca-certificates libicu-dev; \
    fi \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd --system fragpanel \
    && useradd --system --gid fragpanel --home-dir /data --no-create-home --shell /usr/sbin/nologin fragpanel \
    && install -d -o fragpanel -g fragpanel /data
WORKDIR /data
COPY --from=build /out/fragpanel /usr/local/bin/fragpanel
ENV FRAGPANEL_ADDR=:8080 \
    FRAGPANEL_DATA=/data
VOLUME ["/data"]
EXPOSE 8080
USER fragpanel:fragpanel
ENTRYPOINT ["/usr/local/bin/fragpanel"]
