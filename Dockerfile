FROM golang:1.22-alpine AS builder

WORKDIR /app
	
COPY go.mod go.sum ./
RUN go mod download
	
COPY . .
	
RUN CGO_ENABLED=0 GOOS=linux go build -o whodo-api-resources ./cmd/myapp
	
FROM alpine:latest
	
RUN apk --no-cache add ca-certificates
	
WORKDIR /root/
	
COPY --from=builder /app/whodo-api-resources .
	
EXPOSE 8046
	
CMD ["./whodo-api-resources"]