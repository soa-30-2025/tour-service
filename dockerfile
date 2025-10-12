FROM golang:1.25

WORKDIR /app

COPY . .

RUN go mod download
RUN go build -o main .

COPY .env .env

CMD ["./main"]
