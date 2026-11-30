# Build stage

FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o invisibits .

# Runtime stage

FROM alpine:latest

WORKDIR /app

# Copy executable

COPY --from=builder /app/invisibits /usr/local/bin/invisibits
COPY --from=builder /app/webpage /app/webpage

ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["invisibits"]