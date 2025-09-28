# Document Management Server

Кеширующий веб-сервер для управления электронными документами, реализованный на Go с использованием Clean Architecture.

## Возможности

-   ✅ Регистрация и аутентификация пользователей
-   ✅ Загрузка и управление документами (файлы + JSON)
-   ✅ Система прав доступа (публичные документы + гранты)
-   ✅ Кеширование GET/HEAD запросов
-   ✅ Селективная инвалидация кеша
-   ✅ REST API согласно спецификации

## Архитектура

```
handlers → services → repositories → models
     ↓         ↓
middleware   cache/storage
```

### Слои:

-   **Models**: структуры данных
-   **Repositories**: работа с БД (PostgreSQL)
-   **Services**: бизнес-логика и кеширование
-   **Handlers**: HTTP обработчики и middleware

## API Endpoints

### Аутентификация

-   `POST /api/register` - регистрация пользователя
-   `POST /api/auth` - вход в систему
-   `DELETE /api/auth/{token}` - выход из системы

### Документы

-   `POST /api/docs` - загрузка документа
-   `GET /api/docs` - список документов
-   `GET /api/docs/{id}` - получение документа
-   `DELETE /api/docs/{id}` - удаление документа

## Запуск

### Docker Compose (рекомендуемый)

```bash
# Клонирование репозитория
git clone <repo-url>
cd document-server

# Запуск
make docker-run
```

## Конфигурация

Переменные окружения:

-   `DATABASE_URL` - строка подключения к PostgreSQL
-   `ADMIN_TOKEN` - токен администратора для регистрации
-   `PORT` - порт сервера (по умолчанию 8080)
-   `FILES_DIR` - директория для файлов (по умолчанию ./files)
-   `CONFIG_FILE` - путь к JSON файлу конфигурации

## Примеры использования

### Регистрация пользователя

```bash
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{
    "token": "admin_secret_token_123",
    "login": "testuser123",
    "pswd": "TestPass123!"
  }'
```

### Вход в систему

```bash
curl -X POST http://localhost:8080/api/auth \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "login=testuser123&pswd=TestPass123!"
```

### Загрузка документа

```bash
curl -X POST http://localhost:8080/api/docs \
  -F 'meta={"name":"test.jpg","file":true,"public":false,"token":"your_token","mime":"image/jpeg","grant":["user1"]}' \
  -F 'file=@image.jpg'
```

### Получение списка документов

```bash
curl "http://localhost:8080/api/docs?token=your_token&limit=10"
```

## Кеширование

-   **GET/HEAD запросы**: кешируются на 5-15 минут
-   **Создание/изменение/удаление**: инвалидируют соответствующий кеш
-   **Файлы**: кешируются до 1MB размером
-   **Селективная инвалидация**: по паттернам ключей
