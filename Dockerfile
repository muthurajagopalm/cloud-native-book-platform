# -----------------------------
# Stage 1 - Build
# -----------------------------

FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -buildvcs=false -ldflags="-s -w" \
    -o book-api ./cmd/server


# -----------------------------
# Stage 2 - Runtime
# -----------------------------

FROM alpine:3.22

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /app/book-api .

EXPOSE 8080

ENTRYPOINT ["./book-api"]
