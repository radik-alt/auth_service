# syntax=docker/dockerfile:1
# Собирается из корня репозитория (там go.mod):
#   docker build -f gateway/Dockerfile -t gateway .

FROM golang:1.27-alpine AS build
WORKDIR /src

# Сначала только go.mod и go.sum: слой с зависимостями пересобирается, лишь когда они меняются
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY platform/ ./platform/
# gateway импортирует сгенерированные клиенты auth и user
COPY auth/pkg/ ./auth/pkg/
COPY user/pkg/ ./user/pkg/
COPY gateway/ ./gateway/

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/gateway ./gateway/cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/gateway /gateway
EXPOSE 8080
ENTRYPOINT ["/gateway"]
