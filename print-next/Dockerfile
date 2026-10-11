FROM docker.io/library/golang:1.26.1-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /print-next ./cmd/print-next

FROM docker.io/library/alpine:3.23
RUN apk add --no-cache ca-certificates su-exec && adduser -D -u 10001 printer && mkdir /data
COPY --from=build /print-next /usr/local/bin/print-next
COPY entrypoint.sh /usr/local/bin/entrypoint
RUN chmod 755 /usr/local/bin/entrypoint
ENV DATABASE_PATH=/data/print-next.db LISTEN_ADDRESS=:8080
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/entrypoint"]
