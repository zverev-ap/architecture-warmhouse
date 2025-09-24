FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY . .

RUN go mod init temperature-api || true \
 && go mod tidy \
 && CGO_ENABLED=0 GOOS=linux go build -o temperature-api

FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/temperature-api .

EXPOSE 8081

ENV PORT=:8081

CMD ["/app/temperature-api"]



