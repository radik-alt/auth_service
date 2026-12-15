#!/usr/bin/env bash
# Первое получение сертификата Let's Encrypt на новом сервере. Запускать один раз
# из корня репозитория, когда DNS api.<домен> и s3.<домен> уже указывает на сервер.
#
#   ./scripts/init-certs.sh            # боевой сертификат
#   STAGING=1 ./scripts/init-certs.sh  # тестовый (у боевого лимит: 5 неудач в час)
#
# Проблема курицы и яйца: nginx не стартует без файла сертификата, а certbot
# не получит сертификат, пока nginx не отдаёт проверочный файл на порту 80.
# Решение: временный самоподписанный сертификат → старт nginx → настоящий
# сертификат вместо временного → reload nginx.
#
# Дальше продлением занимается сервис certbot, а nginx перечитывает его сам.

set -euo pipefail

cd "$(dirname "$0")/.."

compose() {
    docker compose -f docker-compose.yml -f docker-compose.prod.yml "$@"
}

# DOMAIN и ACME_EMAIL берём из .env (тот же файл читает compose)
env_value() { grep -E "^$1=" .env | tail -n1 | cut -d= -f2-; }
DOMAIN="$(env_value DOMAIN)"
ACME_EMAIL="$(env_value ACME_EMAIL)"
: "${DOMAIN:?set DOMAIN in .env}"
: "${ACME_EMAIL:?set ACME_EMAIL in .env}"

live="/etc/letsencrypt/live/$DOMAIN"

if compose run --rm --no-deps --entrypoint sh certbot -c "test -f $live/fullchain.pem && ! test -f $live/.dummy"; then
    echo "Сертификат для $DOMAIN уже есть — продлевать будет сервис certbot."
    exit 0
fi

echo "==> 1/4 Временный самоподписанный сертификат"
compose run --rm --no-deps --entrypoint sh certbot -c "
    mkdir -p $live &&
    openssl req -x509 -nodes -newkey rsa:2048 -days 1 \
        -keyout $live/privkey.pem -out $live/fullchain.pem -subj /CN=localhost &&
    touch $live/.dummy"

echo "==> 2/4 Запуск nginx"
compose up -d proxy

echo "==> 3/4 Настоящий сертификат на api.$DOMAIN и s3.$DOMAIN"
staging_arg=""
if [ "${STAGING:-0}" = "1" ]; then
    staging_arg="--staging"
fi
# certbot не перезапишет чужую папку live/: удаляем временный сертификат
compose run --rm --no-deps --entrypoint sh certbot -c "
    rm -rf $live /etc/letsencrypt/archive/$DOMAIN /etc/letsencrypt/renewal/$DOMAIN.conf"
compose run --rm --no-deps certbot certonly \
    --webroot -w /var/www/certbot \
    --cert-name "$DOMAIN" \
    -d "api.$DOMAIN" -d "s3.$DOMAIN" \
    --email "$ACME_EMAIL" --agree-tos --no-eff-email \
    $staging_arg

echo "==> 4/4 nginx перечитывает сертификат"
compose exec proxy nginx -s reload

echo "Готово: https://api.$DOMAIN"
