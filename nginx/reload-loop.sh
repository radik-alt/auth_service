#!/bin/sh
# Запускается официальным entrypoint образа nginx перед стартом (/docker-entrypoint.d/).
# certbot продлевает сертификат в общем volume, но nginx держит старый в памяти,
# пока его не перечитать. Поэтому раз в 6 часов делаем мягкий reload
# (без обрыва текущих соединений).
(
    while :; do
        sleep 6h
        nginx -s reload
    done
) &
