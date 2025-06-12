FROM  golang:1.22

WORKDIR /imageboard

COPY go.mod go.sum ./

COPY . .

RUN go build -o main ./cmd/main.go

EXPOSE 3000

CMD ["./main"]

