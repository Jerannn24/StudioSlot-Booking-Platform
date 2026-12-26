FROM golang:1.26-alpine

WORKDIR /app

RUN apk add --no-cache postgresql-client

RUN go install github.com/air-verse/air@latest
RUN go install github.com/pressly/goose/v3/cmd/goose@latest

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN chmod +x ./entrypoint.sh

EXPOSE 8080

ENTRYPOINT ["/bin/sh", "/app/entrypoint.sh"]
CMD ["air", "-c", ".air.toml"]