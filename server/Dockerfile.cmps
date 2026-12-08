FROM golang:1.26.1-alpine

WORKDIR /application

COPY . .

RUN go build -o server ./cmd/api/main.go

EXPOSE 8443

CMD ["./server", "-env=compose"]
