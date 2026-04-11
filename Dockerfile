FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY . .

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /scheduler ./main.go


FROM alpine:latest

WORKDIR /root/

COPY --from=builder /scheduler .
COPY web ./web

ENV TODO_PORT=7540
ENV TODO_DBFILE=scheduler.db

EXPOSE 7540

CMD ["./scheduler"]