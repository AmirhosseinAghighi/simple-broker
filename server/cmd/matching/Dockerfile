FROM golang:1.21-alpine AS builder
WORKDIR /app
ENV GOPROXY=https://goproxy.cn
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /matching ./cmd/matching

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
COPY --from=builder /matching /matching
EXPOSE 50053
ENTRYPOINT ["/matching"]
