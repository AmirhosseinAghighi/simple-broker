FROM golang:1.21-alpine AS builder
WORKDIR /app
ENV GOPROXY=https://goproxy.cn
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /user ./cmd/user

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
COPY --from=builder /user /user
EXPOSE 50051
ENTRYPOINT ["/user"]
