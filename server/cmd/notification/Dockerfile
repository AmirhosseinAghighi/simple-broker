FROM golang:1.21-alpine AS builder
WORKDIR /app
ENV GOPROXY=https://goproxy.cn
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /notification ./cmd/notification

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
COPY --from=builder /notification /notification
EXPOSE 50055 8081
ENTRYPOINT ["/notification"]
