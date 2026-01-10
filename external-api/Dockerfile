FROM golang:1.25.1 AS builder

WORKDIR /app

COPY external-api ./external-api
COPY shared ./shared
RUN cd external-api && go mod tidy && go mod download

RUN cd external-api && CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/main ./cmd/app

FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root

COPY --from=builder /app/main ./main
EXPOSE 8080
CMD ["./main"]