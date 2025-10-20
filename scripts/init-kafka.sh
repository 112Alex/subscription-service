#!/bin/bash

# Скрипт для инициализации Kafka топиков

set -e

echo "Ожидание запуска Kafka..."
sleep 10

echo "Создание Kafka топика subscriptions-topic..."
kafka-topics --bootstrap-server localhost:9092 \
  --create \
  --if-not-exists \
  --topic subscriptions-topic \
  --partitions 3 \
  --replication-factor 1

echo "Список топиков:"
kafka-topics --bootstrap-server localhost:9092 --list

echo "Описание топика subscriptions-topic:"
kafka-topics --bootstrap-server localhost:9092 \
  --describe \
  --topic subscriptions-topic

echo "Kafka топики успешно инициализированы!"