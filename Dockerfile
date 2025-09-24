# Multi-stage build for MyCLI
# Многоэтапная сборка для MyCLI

# Build stage / Этап сборки
FROM golang:1.25-alpine AS builder

# Set working directory / Устанавливаем рабочую директорию
WORKDIR /app

# Install build dependencies / Устанавливаем зависимости для сборки
RUN apk add --no-cache git ca-certificates tzdata

# Copy go mod files / Копируем файлы go mod
COPY go.mod go.sum ./

# Download dependencies / Скачиваем зависимости
RUN go mod download

# Copy source code / Копируем исходный код
COPY . .

# Build the application / Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags '-extldflags "-static"' -o mycli cmd/mycli/main.go

# Final stage / Финальный этап
FROM alpine:latest

# Install ca-certificates for HTTPS / Устанавливаем ca-certificates для HTTPS
RUN apk --no-cache add ca-certificates tzdata

# Create non-root user / Создаем пользователя без root прав
RUN addgroup -g 1001 -S mycli && \
    adduser -u 1001 -S mycli -G mycli

# Set working directory / Устанавливаем рабочую директорию
WORKDIR /app

# Copy binary from builder stage / Копируем бинарник из этапа сборки
COPY --from=builder /app/mycli .

# Copy configuration file / Копируем файл конфигурации
COPY --from=builder /app/mycli.yaml .

# Change ownership / Меняем владельца
RUN chown -R mycli:mycli /app

# Switch to non-root user / Переключаемся на пользователя без root прав
USER mycli

# Expose port for gRPC server / Открываем порт для gRPC сервера
EXPOSE 50051

# Set default command / Устанавливаем команду по умолчанию
CMD ["./mycli", "--help"]
