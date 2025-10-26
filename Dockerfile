# ---- Build stage ----
FROM golang:1.22-alpine AS builder
WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . ./

# Respect platform vars
ARG TARGETOS=linux
ARG TARGETARCH=arm64
ENV CGO_ENABLED=0
RUN GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o server main.go

# ---- Runtime stage ----
FROM gcr.io/distroless/base-debian12
WORKDIR /app

COPY --from=builder /app/server /app/server

# App listens on 8080 by default (can be changed with PORT env var)
EXPOSE 8080
ENV APP_MESSAGE="Hello from my Kubernetes!"
ENTRYPOINT ["/app/server"]