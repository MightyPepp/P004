FROM golang:1.26.1-alpine

WORKDIR /application

COPY . .

RUN go build -o client ./cmd/api/main.go

EXPOSE 8444

CMD ["./client", "-env=docker"]
