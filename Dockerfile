FROM golang:1.22

WORKDIR /app

RUN apt-get update && apt-get install -y postgresql-client

COPY go.mod go.sum ./
COPY . .
COPY wait-for-db.sh .

RUN chmod +x wait-for-db.sh
RUN curl -O https://dl.min.io/client/mc/release/linux-amd64/mc && \
    chmod +x mc && \
    mv mc /usr/local/bin/mc
RUN go build -o main ./cmd/1337bo4rd/main.go

EXPOSE 3000

# Важно: bash нужен для интерпретации &&
CMD ["sh", "-c", "./wait-for-db.sh"]
