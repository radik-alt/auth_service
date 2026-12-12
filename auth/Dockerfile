# syntax=docker/dockerfile:1
# Собирается из корня репозитория (там go.mod):
#   docker build -f auth/Dockerfile -t auth .

FROM golang:1.27-alpine AS build
WORKDIR /src

# Сначала только go.mod и go.sum: слой с зависимостями пересобирается, лишь когда они меняются
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY platform/ ./platform/
COPY auth/ ./auth/
# auth импортирует сгенерированный gRPC-клиент user-сервиса
COPY user/pkg/ ./user/pkg/

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/auth ./auth/cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/auth /auth
EXPOSE 50051
ENTRYPOINT ["/auth"]
