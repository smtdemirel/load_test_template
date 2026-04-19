FROM golang:1.24-alpine

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY go.mod ./
RUN go mod download

COPY . .

EXPOSE 8081

CMD ["go", "run", "."]
