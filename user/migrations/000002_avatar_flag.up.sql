-- Аватар теперь хранится в S3 по ключу users/{id}/avatar (ключ вычисляется из id),
-- а ссылка подписывается при каждом ответе. В БД остаётся только факт «аватар есть».
--
-- Старые значения avatar_url не переносим: это были произвольные строки от клиента,
-- файлов в S3 под ними нет — у всех пользователей has_avatar = false.
--
-- Одна команда ALTER TABLE с двумя действиями выполняется атомарно.
ALTER TABLE users
    DROP COLUMN avatar_url,
    ADD COLUMN  has_avatar BOOLEAN NOT NULL DEFAULT FALSE;
