FROM golang:1.25.3 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /todo .

FROM ubuntu:latest

WORKDIR /app

COPY --from=builder /todo .

COPY --from=builder /app/web ./web

ENV TODO_DBFILE=/app/data/scheduler.db

RUN mkdir -p /app/data

EXPOSE 7540

CMD ["/app/todo"]