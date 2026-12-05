# MeshInspect API: static Go binary on a minimal alpine runtime.

FROM golang:1.27-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/meshinspect-api ./cmd/server

FROM alpine:3.22

# Unprivileged runtime user; mesh files live on a mounted volume.
RUN adduser -D -u 10001 meshinspect
COPY --from=build /out/meshinspect-api /usr/local/bin/meshinspect-api
USER meshinspect
EXPOSE 8080
ENTRYPOINT ["meshinspect-api"]