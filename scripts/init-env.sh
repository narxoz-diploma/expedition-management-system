#!/bin/sh
# Создаёт .env со случайными секретами для локального запуска. Существующий
# файл не трогает: иначе база, созданная со старым паролем, перестала бы пускать.
set -eu
cd "$(dirname "$0")/.."
if [ -f .env ]; then
  echo ".env уже есть, оставляю как есть"
  exit 0
fi
{
  echo "POSTGRES_PASSWORD=$(openssl rand -hex 16)"
  echo "MINIO_PASSWORD=$(openssl rand -hex 16)"
  echo "JWT_SECRET=$(openssl rand -hex 32)"
} > .env
echo ".env создан"
