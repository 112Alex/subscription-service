#!/bin/bash

BASE_URL="http://localhost:8080/api/v1"

echo "=== Тест 1: Health Check ==="
curl -s -X GET "$BASE_URL/health" | jq
echo -e "\n"

echo "=== Тест 2: Создание подписки ==="
RESPONSE=$(curl -s -X POST "$BASE_URL/subscriptions" \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }')
echo "$RESPONSE" | jq
SUBSCRIPTION_ID=$(echo "$RESPONSE" | jq -r '.id')
echo "Created ID: $SUBSCRIPTION_ID"
echo -e "\n"

sleep 1

echo "=== Тест 3: Получение подписки по ID ==="
curl -s -X GET "$BASE_URL/subscriptions/$SUBSCRIPTION_ID" | jq
echo -e "\n"

sleep 1

echo "=== Тест 4: Обновление подписки ==="
curl -s -X PUT "$BASE_URL/subscriptions/$SUBSCRIPTION_ID" \
  -H "Content-Type: application/json" \
  -d '{
    "price": 450
  }' | jq
echo -e "\n"

sleep 1

echo "=== Тест 5: Список подписок ==="
curl -s -X GET "$BASE_URL/subscriptions?limit=5" | jq
echo -e "\n"

sleep 1

echo "=== Тест 6: Вычисление стоимости ==="
curl -s -X GET "$BASE_URL/subscriptions/cost?start_period=01-2025&end_period=12-2025" | jq
echo -e "\n"

sleep 1

echo "=== Тест 7: Статистика кеша ==="
curl -s -X GET "$BASE_URL/cache/stats" | jq
echo -e "\n"

sleep 1

echo "=== Тест 8: Удаление подписки ==="
curl -s -X DELETE "$BASE_URL/subscriptions/$SUBSCRIPTION_ID" | jq
echo -e "\n"

echo "=== Все тесты завершены! ==="
