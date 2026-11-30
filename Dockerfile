# ------------------------------------------------------------
# vCards Go — multi-stage build (single ~30MB static binary)
# ------------------------------------------------------------
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/vcards ./cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=build /out/vcards /app/vcards
# database file + uploads live here; mount a volume to persist them
ENV DB_PATH=/app/storage/vcards.sqlite UPLOAD_DIR=/app/storage/uploads
RUN mkdir -p /app/storage/uploads
VOLUME ["/app/storage"]
EXPOSE 8080
ENTRYPOINT ["/app/vcards"]
