# 1337b04rd

1337b04rd is an anonymous imageboard built in Go that allows users to post threads and comments without registration. It implements Hexagonal Architecture, integrates PostgreSQL and MinIO (S3-compatible) for storage, and uses Rick and Morty API for user avatars. The project is designed for learning backend design patterns, session handling, S3 integration, and writing testable, modular Go applications.

## Features

* Anonymous posting with optional images
* Rick and Morty avatars assigned per session
* Posts auto-archived after inactivity
* Nested threaded comments 
* S3-compatible image storage using MinIO service
* PostgreSQL for relational data
* Session-based user identity with cookies
* Modular Hexagonal Architecture
* RESTful API and HTML templates (Bootstrap-based)

## Getting Started

### Prerequisites

* Go 1.22+
* Docker & Docker Compose

### Installation

Clone the repository:

```bash
git clone https://platform.alem.school/git/alseitkad/1337b04rd.git
cd 1337b04rd
```

Start the full stack with MinIO and PostgreSQL:

```bash
docker-compose up --build
```

App will be available at `http://localhost:8080`

MinIO service will be available at: `http://localhost:9001` (user: `minioadmin`, password: `minioadmin`)

### Usage

```bash
./1337b04rd --help
```

```
hacker board

Usage:
  1337b04rd [--port <N>]
  1337b04rd --help

Options:
  --help       Show this screen.
  --port N     Port number.
```


## Functional Rules

* Posts without comments: archived after 10 minutes
* Posts with comments: archived after 15 minutes from last comment
* Max comment depth: 5
* Avatars assigned on first session, saved in DB
* Avatars fetched from [Rick and Morty API](https://rickandmortyapi.com/)
* Images validated & uploaded to MinIO buckets (`posts`, `comments`)

## Environment Variables

Set these in `.env` or via shell:

```dotenv
DB_HOST=db
DB_PORT=5432
DB_USER=user
DB_PASSWORD=1234
DB_NAME=imageboard
DATABASE_URL=postgres://user:1234@db:5432/imageboard?sslmode=disable

PORT=3000

MINIO_ENDPOINT=minio:9000
MINIO_ACCESSKEY=minioadmin
MINIO_SECRETKEY=minioadmin
MINIO_BUCKET1=posts 
MINIO_BUCKET2=comments
MINIO_REGION=us-east-1

```

## Development

### Build locally

```bash
go build -o 1337b04rd ./cmd/1337b04rd
```

### Run tests

```bash
docker-compose up -d db 
go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out
```

> Code have more than 20% test coverage.



