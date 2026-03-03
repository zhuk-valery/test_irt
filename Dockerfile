FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o /bin/app ./cmd/app

FROM alpine:3.20
WORKDIR /app
COPY --from=build /bin/app /app/app
COPY docs /app/docs
COPY internal/storage/postgres/migrations /app/internal/storage/postgres/migrations
COPY config/local.yaml /app/config/local.yaml
ENV HTTP_ADDR=:8080
ENV CONFIG_PATH=/app/config/local.yaml
EXPOSE 8080
CMD ["/app/app"]
