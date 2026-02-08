FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /apigateway ./cmd/apigateway

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
COPY --from=builder /apigateway /apigateway
EXPOSE 8080 9090
ENTRYPOINT ["/apigateway"]
