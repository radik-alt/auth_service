-- Откат к avatar_url. Ссылки в БД мы не хранили, поэтому восстанавливать нечего:
-- колонка возвращается пустой, как была по умолчанию.
ALTER TABLE users
    DROP COLUMN has_avatar,
    ADD COLUMN  avatar_url TEXT NOT NULL DEFAULT '';
