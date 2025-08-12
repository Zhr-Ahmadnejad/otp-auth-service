# Stage 1: Build
FROM golang:1.22-alpine AS builder
WORKDIR /app

# ابزارهای لازم برای دانلود ماژول‌ها
RUN apk add --no-cache git

# اگر go.sum نداری، فقط go.mod رو کپی کن و دانلود کن
COPY go.mod ./
RUN go mod download

# بقیه سورس
COPY . .

# ساخت باینری
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./main.go

# Stage 2: Run
FROM alpine:3.19
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /app/server .
COPY .env.example .env
EXPOSE 8080
CMD ["./server"]
