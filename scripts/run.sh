#!/bin/bash

# Проверка обновлений и сборка
echo "Собираем проект..."
go build -o bin/vpnbot cmd/bot/main.go

# Запуск бота
echo "Запускаем бота..."
# Убедитесь, что переменные окружения заданы (см. .env.example)
./bin/vpnbot -config config.yaml