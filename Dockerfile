FROM golang:1.26.4-alpine3.23 AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o resource-monitoring-app .

FROM alpine:3.23
RUN addgroup -S -g 10001 app && adduser -S -u 10001 -G app app
USER app
COPY --from=builder /app/resource-monitoring-app /usr/local/bin/resource-monitoring-app
EXPOSE 8080
ENTRYPOINT ["resource-monitoring-app"]
