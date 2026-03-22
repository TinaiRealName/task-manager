# ---- Этап 1: сборка ----
FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

# Устанавливаем swag
RUN go install github.com/swaggo/swag/cmd/swag@latest

# Копируем весь код
COPY . .

# Генерируем swagger docs
RUN swag init -g cmd/main.go

# Собираем бинарник
RUN go build -o task-manager ./cmd/main.go

# ---- Этап 2: финальный образ ----
FROM alpine:3.19

WORKDIR /app

COPY --from=builder /app/task-manager .
COPY --from=builder /app/migrations ./migrations
COPY --from=builder /app/static ./static

EXPOSE 8080

CMD ["./task-manager"]