FROM golang:1.24-alpine AS build

WORKDIR /app
ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o go-api -ldflags="-s -w" ./cmd/main.go

FROM alpine:3.19

WORKDIR /app

RUN adduser -D user

COPY --from=build /app/configs ./configs

COPY --from=build /app/go-api ./go-api

RUN chown user:user ./go-api
RUN chown user:user ./configs

USER user
EXPOSE 8000

CMD ["./go-api", "server"]