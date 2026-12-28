FROM golang:alpine AS builder
ENV GOTOOLCHAIN=auto
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/cineris-provisioner .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates wget && adduser -D -u 10001 cineris
USER cineris
WORKDIR /app
COPY --from=builder /out/cineris-provisioner /app/cineris-provisioner
EXPOSE 8090
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s \
  CMD wget -qO- http://127.0.0.1:8090/healthz >/dev/null 2>&1 || exit 1
ENTRYPOINT ["/app/cineris-provisioner", "-config", "/config/config.yaml"]
