FROM golang:1.24-alpine AS build
WORKDIR /go/src/github.com/the-pilot-club/tpc-discord-bot
COPY go.mod go.sum ./
RUN go mod download
# Copy the whole source tree; .dockerignore keeps secrets and local files out.
# static-text/*.md is read at runtime relative to this directory.
COPY . .
RUN go build -o bin/bot ./cmd/main.go
ENTRYPOINT ["bin/bot"]
