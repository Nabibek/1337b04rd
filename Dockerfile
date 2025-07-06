FROM  golang:1.22

WORKDIR /app

COPY go.mod go.sum ./

COPY . .
COPY wait-for-db.sh .
RUN chmod +x wait-for-db.sh


RUN go build -o main ./cmd/main.go

EXPOSE 3000

CMD ["./main"]

