FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY ../final-project-go-sprint .
RUN go build -o scheduler .

FROM alpine:3.23.3

WORKDIR /app

COPY --from=builder /app/scheduler ./scheduler
COPY --from=builder /app/web ./web

EXPOSE 7540

ENV TODO_PORT=7540
ENV TODO_DBFILE=/app/scheduler.db

CMD ["./scheduler"]