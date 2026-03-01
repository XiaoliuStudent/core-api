FROM golang:1.25-alpine AS builder

WORKDIR /app

ENV HTTP_PROXY=http://192.168.233.1:10809; HTTPS_PROXY=http://192.168.233.1:10809

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o app ./cmd/server/main.go

FROM alpine:3.19

WORKDIR /app

COPY --from=builder /app/app .
COPY --from=builder /app/etc ./etc

RUN addgroup -S app && adduser -S app -G app

USER app

EXPOSE 5001

ENTRYPOINT ["./app"]