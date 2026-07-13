# tg-mailer

Telegram-бот, позволяющий компаниям мониторить чаты в Telegram и искать лидов по ключевым словам.

## Сборка

1. Необходимо собрать образ tdlib:
```
docker build -t tdlib:latest -f .infrastructure/tdlib/Dockerfile .
```

## Конфиг

| Название параметра  | Описание                                     |
| ------------------- | -------------------------------------------- |
| `POSTGRES_DB`       | Название БД в Postgres                       |
| `POSTGRES_USER`     | Имя пользователя в Postgres                  |
| `POSTGRES_PASSWORD` | Пароль в Postgres                            |
| `REDIS_PASSWORD`    | Пароль Redis                                 |
| `REDIS_DB`          | База данных Redis (число)                    |
| `TG_BOT_TOKEN`      | Токен бота в ТГ                              |
| `AUTH_TG_BOT_TOKEN` | Токен от бота в ТГ для авторизации аккаунтов |
| `AUTH_CHAT_ID`      | Чат с ботом в ТГ для авторизации аккаунтов   |


