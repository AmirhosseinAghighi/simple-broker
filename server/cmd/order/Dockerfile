FROM golang:1.21-alpine AS builder
WORKDIR /app

ENV GOPROXY=https://goproxy.cn

COPY go.mod go.sum ./
RUN go mod download -x
COPY . .
RUN CGO_ENABLED=0 go build -o /order ./cmd/order

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
COPY --from=builder /order /order
EXPOSE 50052
ENTRYPOINT ["/order"]
