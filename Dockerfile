# Phase 1 - build
FROM golang:1.24.4-alpine AS builder
ENV CGO_ENABLED=0 GOOS=linux
WORKDIR /go/src
COPY src/ ./
RUN go mod download
RUN go build -a -mod readonly -o myprogram \
    -ldflags '-s -w -extldflags "-static"' .
# Phase 2 - run
FROM alpine:latest
COPY --from=builder /go/src/myprogram /usr/local/bin/
CMD ["/usr/local/bin/myprogram"]
