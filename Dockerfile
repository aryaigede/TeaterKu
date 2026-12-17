# Image TeaterKu: tahap build memakai Go, tahap akhir hanya berisi binary.

# --- Tahap 1: build ---
FROM golang:1.25-alpine AS build
WORKDIR /src

# Dependency diunduh lebih dulu supaya lapisan ini tersimpan di cache dan tidak
# diunduh ulang setiap kali kode berubah.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO dimatikan supaya binary berdiri sendiri dan bisa berjalan di Alpine.
# Data zona waktu sudah ikut lewat import time/tzdata di main.go.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/teaterku .

# --- Tahap 2: image akhir ---
FROM alpine:3.22

# Aplikasi berjalan sebagai user biasa, bukan root. Folder logs dibuat di sini
# dan diberikan ke user itu karena logger menulis ke logs/app.log.
RUN addgroup -S app && adduser -S -G app -H app \
    && mkdir -p /app/logs && chown app:app /app/logs

WORKDIR /app
COPY --from=build /out/teaterku /app/teaterku

USER app
EXPOSE 3000

# Argumen di CMD bisa diganti, misalnya: docker compose run --rm api -role=seed
ENTRYPOINT ["/app/teaterku"]
CMD ["-role=api"]
