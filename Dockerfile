FROM golang:1.24-alpine AS builder

WORKDIR /app
 
RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o ethereum-proxy-app ./cmd/ 

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/ethereum-proxy-app .

EXPOSE 8080
EXPOSE 9000

CMD ["./ethereum-proxy-app"]
