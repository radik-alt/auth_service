# syntax=docker/dockerfile:1
# Собирается из корня репозитория (там go.mod):
#   docker build -f user/Dockerfile -t user .

FROM golang:1.27-alpine AS build
WORKDIR /src

# Сначала только go.mod и go.sum: слой с зависимостями пересобирается, лишь когда они меняются
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY platform/ ./platform/
COPY user/ ./user/

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/user ./user/cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/user /user
EXPOSE 50051
ENTRYPOINT ["/user"]
