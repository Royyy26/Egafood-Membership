# Image backend untuk staging (dokumen 50 §7, VPS). Satu kontainer menjalankan `api` dan `worker`.
# Konteks build: folder backend/. Semua nilai rahasia datang dari env platform, tidak ada di image.
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/membership ./cmd/membership

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 app
WORKDIR /app
COPY --from=build /out/membership /usr/local/bin/membership
COPY testdata/fixtures/staging-demo.json /app/fixtures/staging-demo.json
COPY deploy/start.sh /app/start.sh
RUN chmod 0755 /app/start.sh
ENV APP_ENV=staging ACCURATE_MODE=fixture ACCURATE_FIXTURE_FILE=/app/fixtures/staging-demo.json \
    OTP_SENDER=log PUSH_SENDER=log TRUST_PROXY=false
# TRUST_PROXY bawaan false (X-Forwarded-For pertama bisa dipalsukan); compose VPS menyalakannya karena backend hanya
# dicapai lewat Caddy yang menimpa header itu.
# Volume gambar dipasang di BLOB_DIR (mis. /data/blob). Image tidak berisi rahasia.
CMD ["/app/start.sh"]
