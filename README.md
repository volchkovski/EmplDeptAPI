# EmplDeptAPI

[![Repository](https://img.shields.io/badge/GitHub-Repository-blue)](https://github.com/volchkovski/EmplDeptAPI)

REST API для управления организационной структурой: подразделения (дерево) и сотрудники.

## Стек

- Go, `net/http`
- GORM + PostgreSQL
- Миграции [goose](https://github.com/pressly/goose)
- Docker / Docker Compose

## Быстрый старт

```bash
docker compose up --build
```

или через Makefile:

```bash
make up
```

API: `http://localhost:8080`  
Healthcheck: `GET /health`

Остановка:

```bash
docker compose down
# или: make down
```

## Локальный запуск (без Docker)

1. Поднять PostgreSQL и создать БД `empldept`.
2. Задать переменные окружения (см. `docker-compose.yml`).
3. Запустить:

```bash
go run ./cmd/api
```

Миграции применяются автоматически при старте.

## API

| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/departments/` | Создать подразделение |
| GET | `/departments/{id}` | Подразделение + сотрудники + поддерево (`depth`, `include_employees`) |
| PATCH | `/departments/{id}` | Обновить имя и/или родителя |
| DELETE | `/departments/{id}` | Удалить (`mode=cascade\|reassign`) |
| POST | `/departments/{id}/employees/` | Создать сотрудника |

### Примеры

```bash
# Создать корневое подразделение
curl -s -X POST http://localhost:8080/departments/ \
  -H 'Content-Type: application/json' \
  -d '{"name":"Engineering"}'

# Создать дочернее
curl -s -X POST http://localhost:8080/departments/ \
  -H 'Content-Type: application/json' \
  -d '{"name":"Backend","parent_id":1}'

# Получить с деревом на 2 уровня
curl -s 'http://localhost:8080/departments/1?depth=2'

# Создать сотрудника
curl -s -X POST http://localhost:8080/departments/1/employees/ \
  -H 'Content-Type: application/json' \
  -d '{"full_name":"Alice","position":"Developer"}'

# Удалить с каскадом
curl -s -X DELETE 'http://localhost:8080/departments/2?mode=cascade'
```

## Структура проекта

```
cmd/api/              — точка входа
internal/
  app/                — сборка приложения
  config/             — конфигурация из env
  migrate/            — goose-миграции (embed)
  models/             — доменные модели
  repository/         — интерфейсы и PostgreSQL (GORM)
  service/            — бизнес-логика и валидация
  transport/http/     — HTTP-сервер, роутер, handlers
docker-compose.yml
Dockerfile
```

## Тесты

```bash
go test ./...
# или: make test
```

Моки генерируются через [go.uber.org/mock](https://github.com/uber-go/mock):

```bash
make mocks
```

## Переменные окружения

| Переменная | По умолчанию | Описание |
|------------|--------------|----------|
| HTTP_ADDR | `:8080` | Адрес HTTP-сервера |
| DB_HOST | `localhost` | Хост PostgreSQL |
| DB_PORT | `5432` | Порт |
| DB_USER | `postgres` | Пользователь |
| DB_PASSWORD | `postgres` | Пароль |
| DB_NAME | `empldept` | Имя БД |
| DB_SSLMODE | `disable` | SSL mode |
