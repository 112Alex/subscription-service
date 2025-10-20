# Отправляем сообщение в Kafka топик
docker exec -it subscriptions_kafka kafka-console-producer \
  --broker-list localhost:9092 \
  --topic subscriptions-topic << MESSAGE
{
  "service_name": "ChatGPT Plus",
  "price": 600,
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "start_date": "10-2025"
}
MESSAGE

echo "Сообщение отправлено в Kafka!"

# Запуск:
# chmod +x test-kafka-producer.sh
