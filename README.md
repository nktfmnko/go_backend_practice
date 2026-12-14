<h1>Backend Task Management API</h1>

<h2>Backend-приложение на Go для управления пользователями, задачами и статистикой с поддержкой аутентификации через SSO/JWT и встроенным AI-ассистентом с поддержкой Tool Calling.</h2>

Проект реализует CRUD для пользователей и задач, получение статистики, аутентификацию и авторизацию пользователей, кэширование в Redis, rate limiting, сбор метрик в Prometheus и чат с LLM-ассистентом по HTTP и gRPC (включая стриминг ответов).

<h3>Стек</h3>

- Язык: Go
- БД и кэш: PostgreSQL (pgx), Redis
- Транспорт: net/http, gRPC (Unary + Server Streaming)
- Аутентификация: JWT, gRPC-клиент для SSO-сервиса
- AI / LLM: OpenRouter API (Tool Calling, Streaming)
- Инфраструктура и наблюдаемость: Docker Compose, golang-migrate, zap, Prometheus

<h3>Архитектура</h3>
Проект построен с использованием многослойной архитектуры:

HTTP / gRPC Request
  → Middleware / Interceptors (Logging, IP Rate Limiter, JWT Auth, Metrics)
  → Transport (HTTP Handlers / gRPC Servers)
  → Service Layer (бизнес-логика, проверка прав доступа, AI-агент + Tools)
  → Repository (Redis Cache → PostgreSQL)

<h3>REST API</h3>

**Users**

| Метод	| Эндпоинт |	Описание |
| -------- | -------- | -------- |
| POST | /users | Создание пользователя |
| GET	| /users/{id}	| Получение пользователя |
| GET	| /users	| Получение списка пользователей |
| PATCH	| /users/{id}	| Обновление пользователя |
| DELETE | /users/{id}	| Удаление пользователя |

**Tasks**

| Метод	| Эндпоинт |	Описание |
| -------- | -------- | -------- |
| POST | /tasks | Создание задачи |
| GET	| /tasks/{id}	| Получение задачи |
| GET	| /tasks	| Получение списка задач |
| PATCH	| /tasks/{id}	| Обновление задачи |
| DELETE | /tasks/{id}	| Удаление задачи |

**Statistics**

| Метод	| Эндпоинт |	Описание |
| -------- | -------- | -------- |
| GET	| /statistics	| Получение статистики по задачам |

**Assistant**

| Метод	| Эндпоинт |	Описание |
| -------- | -------- | -------- |
| POST	| /chat	| Запрос к AI-ассистенту (с поддержкой Tool Calling и стриминга) |

<h3>Примеры запросов</h3>

Создание пользователя
```bash
curl -X POST http://localhost:5050/users \
  -H "Authorization: Bearer <JWT_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"full_name":"Иван Иванов","phone_number":"+79991234567"}'
```

Получение пользователя
```bash
curl http://localhost:5050/users/1 \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

Получение списка пользователей
```bash
curl "http://localhost:5050/users?limit=10&offset=0" \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

Обновление пользователя
```bash
curl -X PATCH http://localhost:5050/users/1 \
  -H "Authorization: Bearer <JWT_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"full_name":"Пётр Петров"}'
```

Удаление пользователя
```bash
curl -X DELETE http://localhost:5050/users/1 \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

Создание задачи
```bash
curl -X POST http://localhost:5050/tasks \
  -H "Authorization: Bearer <JWT_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"title":"title","description":"description"}'
```

Получение задачи
```bash
curl http://localhost:5050/tasks/1 \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

Получение списка задач
```bash
curl "http://localhost:5050/tasks?limit=10&offset=0" \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

Обновление задачи
```bash
curl -X PATCH http://localhost:5050/tasks/1 \
  -H "Authorization: Bearer <JWT_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"title":"myTitle"}'
```

Удаление задачи
```bash
curl -X DELETE http://localhost:5050/tasks/1 \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

Получение статистики
```bash
curl http://localhost:5050/statistics \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

Запрос к AI-ассистенту
```bash
curl -X POST http://localhost:5050/chat \
  -H "Authorization: Bearer <JWT_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"message":"Пришли все задачи пользователя Никита"}'
```

Помимо HTTP-интерфейса, проект поддерживает gRPC API (контракты описаны в директории `api/proto/v1`).

**Сервисы и методы:**

* **`UserService`**
  * `CreateUser` — Создание пользователя
  * `GetUser` — Получение пользователя по ID
  * `GetUsers` — Получение списка пользователей (с пагинацией)
  * `UpdateUser` — Обновление пользователя
  * `DeleteUser` — Удаление пользователя

* **`TaskService`**
  * `CreateTask` — Создание задачи
  * `GetTask` — Получение задачи по ID
  * `GetTasks` — Получение списка задач (с пагинацией)
  * `UpdateTask` — Обновление задачи
  * `DeleteTask` — Удаление задачи

* **`StatisticsService`**
  * `GetStatistics` — Получение статистики по задачам
 
* **`AssistantService`**
  * `Chat (server streaming)` — Потоковый диалог с AI-ассистентом и выполнением инструментов (Tool Calling)


# Запуск проекта
```bash
make run
```
