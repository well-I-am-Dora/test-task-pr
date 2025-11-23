FROM golang:alpine

LABEL authors="darya"

WORKDIR /app

ADD go.mod .

COPY . .

RUN go build -o main cmd/main.go

CMD ["./main"]