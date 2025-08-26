FROM golang:1.25 AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build

FROM alpine:3
RUN apk add --update --no-cache ca-certificates
COPY --from=builder /app/log_output /bin/log_output
CMD ["/bin/log_output"]
LABEL org.opencontainers.image.source=https://github.com/kare/devops-with-kubernetes
