# Next.js Infrastructure Platform — Техническое задание

> Версия: 1.0 | Дата: 2026-03-22
> На основе: [BUSINESS_REQUIREMENTS.md](./BUSINESS_REQUIREMENTS.md)

---

## 1. Обзор системы

### 1.1 Назначение

Платформа `next_js_infra` автоматизирует полный цикл деплоя Next.js приложений: приём исходного кода → сборка → запуск в изолированном контейнере → маршрутизация трафика → мониторинг.

### 1.2 Границы системы

Платформа управляет только Next.js приложениями. Она НЕ является:
- Оркестратором общего назначения (не Kubernetes)
- CI/CD системой (не запускает произвольные пайплайны)
- Хостинг-провайдером (работает на инфраструктуре пользователя)

### 1.3 Системные требования к серверу

| Параметр | Минимум | Рекомендуется |
|----------|---------|---------------|
| CPU | 2 vCPU | 4+ vCPU |
| RAM | 4 GB | 8+ GB |
| Диск | 40 GB SSD | 100+ GB SSD |
| ОС | Ubuntu 22.04 / Debian 12 | Ubuntu 24.04 |
| Docker | 24.0+ | latest stable |
| Сеть | Публичный IP, порты 80/443 | + порт 22 для Git |

---

## 2. Архитектура

### 2.1 Компоненты и их взаимодействие

```
                    ┌──────────────┐
                    │   Клиенты    │
                    │ Browser/CLI/ │
                    │   Webhook    │
                    └──────┬───────┘
                           │ :80/:443
                           ▼
                 ┌─────────────────────┐
                 │      Traefik        │
                 │  (reverse proxy)    │
                 │                     │
                 │ ┌─────────────────┐ │
                 │ │ Let's Encrypt   │ │
                 │ │ ACME resolver   │ │
                 │ └─────────────────┘ │
                 └──┬──────────┬───────┘
                    │          │
        ┌───────────┘          └────────────┐
        ▼                                   ▼
┌───────────────┐                 ┌─────────────────┐
│ Platform API  │                 │ App Containers   │
│   :8080       │                 │                  │
│               │    Docker API   │ ┌──────┐ ┌─────┐│
│ ┌───────────┐ │◄───────────────►│ │App 1 │ │App 2││
│ │ Web UI    │ │                 │ └──────┘ └─────┘│
│ │ (embedded)│ │                 │  ...             │
│ └───────────┘ │                 └─────────────────┘
└───────┬───────┘                         ▲
        │                                 │
        ▼                                 │
┌───────────────┐                 ┌───────┴─────────┐
│  PostgreSQL   │                 │  Docker Network  │
│   :5432       │                 │  (per project)   │
│               │                 └─────────────────┘
│ ┌───────────┐ │
│ │ platform  │ │  ← схема платформы
│ │ proj_xxx  │ │  ← схема проекта (опционально)
│ └───────────┘ │
└───────────────┘
```

### 2.2 Технологический стек

| Слой | Технология | Обоснование |
|------|-----------|-------------|
| Platform API | Go 1.22+ | Высокая производительность, один бинарник, богатая stdlib |
| HTTP router | chi | Лёгкий, idiomatic, middleware-совместимый |
| ORM / миграции | sqlc + goose | Type-safe SQL, контролируемые миграции |
| Web UI | Встроенный SPA (React + Vite) | embed.FS в Go бинарник, один артефакт деплоя |
| Reverse Proxy | Traefik v3 | Нативная интеграция с Docker, автоматический ACME |
| Database | PostgreSQL 16 | Надёжность, схемы для изоляции, JSONB для метаданных |
| Container Runtime | Docker Engine API (Go SDK) | Программное управление контейнерами из Go |
| CLI | Go (cobra) | Кросс-платформенный бинарник |
| Шифрование | AES-256-GCM | Authenticated encryption для env vars |

### 2.3 Сетевая модель

```
Docker networks:
├── nji_proxy          ← Traefik + все app-контейнеры (для маршрутизации)
├── nji_internal       ← Platform API + PostgreSQL (внутренняя связь)
├── nji_proj_<id>      ← Изолированная сеть проекта (опционально)
```

- Traefik подключён к `nji_proxy` и видит все app-контейнеры
- App-контейнеры подключены к `nji_proxy` (для получения трафика) и опционально к `nji_proj_<id>` (для связи между сервисами одного проекта)
- Platform API подключён к `nji_internal` (доступ к PostgreSQL) и `nji_proxy` (для UI)
- App-контейнеры НЕ имеют доступа к `nji_internal` — изоляция от БД платформы

---

## 3. Структура проекта

```
next_js_infra/
├── cmd/
│   ├── server/              ← Точка входа Platform API
│   │   └── main.go
│   └── cli/                 ← Точка входа CLI
│       └── main.go
├── internal/
│   ├── api/                 ← HTTP handlers и middleware
│   │   ├── router.go
│   │   ├── middleware/
│   │   │   ├── auth.go
│   │   │   ├── ratelimit.go
│   │   │   └── logging.go
│   │   └── handlers/
│   │       ├── projects.go
│   │       ├── deployments.go
│   │       ├── envvars.go
│   │       ├── domains.go
│   │       ├── monitoring.go
│   │       └── auth.go
│   ├── domain/              ← Бизнес-логика (чистая, без зависимостей от infra)
│   │   ├── project.go
│   │   ├── deployment.go
│   │   ├── envvar.go
│   │   ├── domain.go
│   │   └── user.go
│   ├── service/             ← Сервисный слой (оркестрация)
│   │   ├── project_service.go
│   │   ├── deploy_service.go
│   │   ├── envvar_service.go
│   │   ├── domain_service.go
│   │   └── monitor_service.go
│   ├── repository/          ← Доступ к данным (PostgreSQL)
│   │   ├── queries/         ← SQL-файлы для sqlc
│   │   ├── migrations/      ← Миграции goose
│   │   ├── project_repo.go
│   │   ├── deployment_repo.go
│   │   └── envvar_repo.go
│   ├── docker/              ← Интеграция с Docker Engine API
│   │   ├── client.go
│   │   ├── builder.go
│   │   ├── container.go
│   │   └── network.go
│   ├── proxy/               ← Управление конфигурацией Traefik
│   │   └── traefik.go
│   ├── crypto/              ← Шифрование/дешифрование
│   │   └── aes.go
│   ├── monitor/             ← Сбор метрик и health checks
│   │   ├── collector.go
│   │   ├── healthcheck.go
│   │   └── notifier.go
│   └── config/              ← Конфигурация приложения
│       └── config.go
├── web/                     ← Исходники Web UI (React + Vite)
│   ├── src/
│   ├── package.json
│   └── vite.config.ts
├── deploy/                  ← Docker/Compose файлы платформы
│   ├── docker-compose.yml
│   ├── Dockerfile           ← Dockerfile самой платформы
│   └── traefik/
│       └── traefik.yml
├── templates/               ← Шаблоны Dockerfile для сборки Next.js
│   └── nextjs.Dockerfile
├── docs/
│   ├── BUSINESS_REQUIREMENTS.md
│   └── TECHNICAL_SPEC.md
├── go.mod
├── go.sum
├── Makefile
└── CLAUDE.md
```

---

## 4. Схема базы данных

### 4.1 Схема `platform` (основная)

```sql
-- Пользователи платформы
CREATE TABLE users (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email       VARCHAR(255) UNIQUE NOT NULL,
    password    VARCHAR(255) NOT NULL,           -- bcrypt hash
    role        VARCHAR(20) NOT NULL DEFAULT 'admin',  -- MVP: только admin
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- API-ключи для CLI и CI/CD
CREATE TABLE api_keys (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name        VARCHAR(100) NOT NULL,
    key_hash    VARCHAR(255) NOT NULL,           -- SHA-256 hash ключа
    prefix      VARCHAR(8) NOT NULL,             -- первые 8 символов (для идентификации)
    last_used   TIMESTAMPTZ,
    expires_at  TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Проекты
CREATE TABLE projects (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(100) UNIQUE NOT NULL,  -- уникальное имя (slug)
    display_name    VARCHAR(255) NOT NULL,
    description     TEXT,
    git_url         VARCHAR(500),                  -- URL репозитория (опционально)
    git_branch      VARCHAR(100) DEFAULT 'main',
    build_command   VARCHAR(500) DEFAULT 'npm run build',
    install_command VARCHAR(500) DEFAULT 'npm install',
    node_version    VARCHAR(20) DEFAULT '20',
    port            INTEGER DEFAULT 3000,          -- порт внутри контейнера
    cpu_limit       FLOAT DEFAULT 1.0,             -- CPU cores
    memory_limit    BIGINT DEFAULT 536870912,       -- bytes (512 MB)
    auto_deploy     BOOLEAN DEFAULT true,          -- деплой при push
    status          VARCHAR(20) NOT NULL DEFAULT 'created',
    -- status: created | building | running | stopped | error
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Домены
CREATE TABLE domains (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id  UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    domain      VARCHAR(255) UNIQUE NOT NULL,
    is_primary  BOOLEAN DEFAULT false,
    ssl_status  VARCHAR(20) DEFAULT 'pending',
    -- ssl_status: pending | active | error
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Переменные окружения
CREATE TABLE env_vars (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    key             VARCHAR(255) NOT NULL,
    encrypted_value BYTEA NOT NULL,                -- AES-256-GCM encrypted
    nonce           BYTEA NOT NULL,                -- GCM nonce (12 bytes)
    is_build_arg    BOOLEAN DEFAULT false,         -- доступна при сборке
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(project_id, key)
);

-- Деплои
CREATE TABLE deployments (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    source          VARCHAR(20) NOT NULL,
    -- source: git | archive | cli | image
    git_commit      VARCHAR(40),
    git_message     TEXT,
    docker_image    VARCHAR(500),                  -- итоговый image tag
    container_id    VARCHAR(64),                   -- Docker container ID
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',
    -- status: pending | building | deploying | running | stopped | failed
    build_log       TEXT,
    error_message   TEXT,
    deployed_by     UUID REFERENCES users(id),
    started_at      TIMESTAMPTZ,
    finished_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Индексы
CREATE INDEX idx_deployments_project_id ON deployments(project_id);
CREATE INDEX idx_deployments_status ON deployments(status);
CREATE INDEX idx_deployments_created_at ON deployments(created_at DESC);
CREATE INDEX idx_domains_project_id ON domains(project_id);
CREATE INDEX idx_env_vars_project_id ON env_vars(project_id);
CREATE INDEX idx_api_keys_prefix ON api_keys(prefix);
```

### 4.2 Жизненный цикл данных

- При удалении проекта — каскадное удаление доменов, env vars, деплоев
- Логи сборки (`build_log`) хранятся только для последних 20 деплоев (ротация при создании нового)
- Docker images старых деплоев удаляются при успешном деплое нового (хранится N=3 последних для rollback)

---

## 5. API спецификация

### 5.1 Аутентификация

Два механизма:
- **Session-based** для Web UI: `POST /api/auth/login` → HttpOnly cookie (`nji_session`)
- **API Key** для CLI/CI: заголовок `Authorization: Bearer njikey_<key>`

Формат API-ключа: `njikey_<32 случайных символа>`. В БД хранится SHA-256 hash. Поиск по prefix (первые 8 символов).

### 5.2 REST API endpoints

Базовый путь: `/api/v1`

#### Аутентификация

| Метод | Путь | Описание | Auth |
|-------|------|----------|------|
| POST | /api/auth/login | Вход (email + password) | - |
| POST | /api/auth/logout | Выход | Session |
| GET | /api/auth/me | Текущий пользователь | Any |

#### Проекты

| Метод | Путь | Описание | Auth |
|-------|------|----------|------|
| GET | /api/v1/projects | Список проектов | Any |
| POST | /api/v1/projects | Создать проект | Any |
| GET | /api/v1/projects/{id} | Детали проекта | Any |
| PATCH | /api/v1/projects/{id} | Обновить проект | Any |
| DELETE | /api/v1/projects/{id} | Удалить проект (+ контейнеры, images) | Any |

#### Деплой

| Метод | Путь | Описание | Auth |
|-------|------|----------|------|
| POST | /api/v1/projects/{id}/deploy | Запустить деплой (git/image) | Any |
| POST | /api/v1/projects/{id}/deploy/upload | Загрузить архив и задеплоить | Any |
| GET | /api/v1/projects/{id}/deployments | Список деплоев | Any |
| GET | /api/v1/projects/{id}/deployments/{did} | Детали деплоя | Any |
| GET | /api/v1/projects/{id}/deployments/{did}/logs | Лог сборки | Any |
| POST | /api/v1/projects/{id}/deployments/{did}/rollback | Откат на этот деплой | Any |

#### Переменные окружения

| Метод | Путь | Описание | Auth |
|-------|------|----------|------|
| GET | /api/v1/projects/{id}/env | Список (ключи без значений) | Any |
| PUT | /api/v1/projects/{id}/env | Bulk-обновление env vars | Any |
| DELETE | /api/v1/projects/{id}/env/{key} | Удалить переменную | Any |

При `GET /env` значения НЕ возвращаются — только ключи, `is_build_arg`, даты. Это требование безопасности.

#### Домены

| Метод | Путь | Описание | Auth |
|-------|------|----------|------|
| GET | /api/v1/projects/{id}/domains | Список доменов проекта | Any |
| POST | /api/v1/projects/{id}/domains | Привязать домен | Any |
| DELETE | /api/v1/projects/{id}/domains/{did} | Отвязать домен | Any |

#### Мониторинг

| Метод | Путь | Описание | Auth |
|-------|------|----------|------|
| GET | /api/v1/projects/{id}/logs | Live-логи контейнера (SSE) | Any |
| GET | /api/v1/projects/{id}/metrics | Текущие метрики (CPU/RAM/Net) | Any |
| GET | /api/v1/projects/{id}/health | Статус health check | Any |
| GET | /api/v1/system/health | Здоровье платформы | - |

#### Webhooks (входящие)

| Метод | Путь | Описание | Auth |
|-------|------|----------|------|
| POST | /api/webhooks/github | GitHub push webhook | HMAC |
| POST | /api/webhooks/gitlab | GitLab push webhook | Token |
| POST | /api/webhooks/gitea | Gitea push webhook | HMAC |

Webhook-авторизация: HMAC-SHA256 с per-project secret для GitHub/Gitea, token header для GitLab.

#### API-ключи

| Метод | Путь | Описание | Auth |
|-------|------|----------|------|
| GET | /api/v1/api-keys | Список ключей | Session |
| POST | /api/v1/api-keys | Создать ключ (возвращает plain text один раз) | Session |
| DELETE | /api/v1/api-keys/{id} | Отозвать ключ | Session |

### 5.3 Формат ответов

```json
// Успех
{
  "data": { ... },
  "meta": {
    "total": 42,
    "page": 1,
    "per_page": 20
  }
}

// Ошибка
{
  "error": {
    "code": "project_not_found",
    "message": "Project with ID xxx not found"
  }
}
```

HTTP-коды: 200 (OK), 201 (Created), 204 (No Content), 400 (Bad Request), 401 (Unauthorized), 404 (Not Found), 409 (Conflict), 422 (Validation Error), 429 (Rate Limit), 500 (Internal Error).

### 5.4 Rate Limiting

| Endpoint | Лимит |
|----------|-------|
| POST /api/auth/login | 5 req/min per IP |
| POST /api/webhooks/* | 30 req/min per project |
| Остальные API | 60 req/min per user |

Реализация: in-memory sliding window (пакет `golang.org/x/time/rate`). При превышении — HTTP 429 с заголовком `Retry-After`.

---

## 6. Пайплайн деплоя

### 6.1 Общая последовательность

```
Trigger (git push / upload / CLI / image)
    │
    ▼
┌──────────────────┐
│ 1. Validate      │  Проверка входных данных, прав доступа
└────────┬─────────┘
         ▼
┌──────────────────┐
│ 2. Prepare       │  Клонирование / распаковка / pull image
└────────┬─────────┘
         ▼
┌──────────────────┐
│ 3. Build         │  Docker build (multi-stage)
└────────┬─────────┘
         ▼
┌──────────────────┐
│ 4. Deploy        │  Запуск нового контейнера
└────────┬─────────┘
         ▼
┌──────────────────┐
│ 5. Health Check  │  Ожидание ответа от health endpoint
└────────┬─────────┘
         ▼
┌──────────────────┐
│ 6. Switch        │  Обновление Traefik labels, переключение трафика
└────────┬─────────┘
         ▼
┌──────────────────┐
│ 7. Cleanup       │  Остановка старого контейнера, удаление старых images
└──────────────────┘
```

### 6.2 Шаблон Dockerfile для сборки Next.js

```dockerfile
# templates/nextjs.Dockerfile
FROM node:${NODE_VERSION}-alpine AS deps
WORKDIR /app
COPY package.json package-lock.json* yarn.lock* pnpm-lock.yaml* ./
RUN \
  if [ -f yarn.lock ]; then yarn install --frozen-lockfile; \
  elif [ -f pnpm-lock.yaml ]; then corepack enable pnpm && pnpm install --frozen-lockfile; \
  elif [ -f package-lock.json ]; then npm ci; \
  else npm install; \
  fi

FROM node:${NODE_VERSION}-alpine AS builder
WORKDIR /app
COPY --from=deps /app/node_modules ./node_modules
COPY . .
${BUILD_ENV_ARGS}
RUN ${BUILD_COMMAND}

FROM node:${NODE_VERSION}-alpine AS runner
WORKDIR /app
ENV NODE_ENV=production
RUN addgroup --system --gid 1001 nodejs && \
    adduser --system --uid 1001 nextjs
COPY --from=builder /app/public ./public
COPY --from=builder --chown=nextjs:nodejs /app/.next/standalone ./
COPY --from=builder --chown=nextjs:nodejs /app/.next/static ./.next/static
USER nextjs
EXPOSE ${PORT}
ENV PORT=${PORT}
CMD ["node", "server.js"]
```

Шаблон параметризируется через Platform API перед сборкой. Переменные (`NODE_VERSION`, `BUILD_COMMAND`, `PORT`, `BUILD_ENV_ARGS`) подставляются из настроек проекта.

### 6.3 Zero-downtime деплой

1. Новый контейнер запускается с суффиксом `-new` (например `nji-app-myproject-new`)
2. Health check: `GET http://container:PORT/` ожидает HTTP 200 (таймаут: 60 сек, интервал: 2 сек)
3. При успешном health check:
   - На новый контейнер навешиваются Traefik labels (`traefik.enable=true`, routing rules)
   - Старый контейнер лишается Traefik labels
   - Ожидание 10 сек для завершения in-flight запросов
   - Остановка и удаление старого контейнера
   - Переименование нового контейнера (убирается суффикс `-new`)
4. При провале health check:
   - Новый контейнер останавливается и удаляется
   - Деплой помечается как `failed`
   - Отправляется уведомление

### 6.4 Rollback

- Платформа хранит 3 последних Docker image каждого проекта
- Rollback = запуск деплоя из сохранённого image (пропуск шагов 2-3)
- Rollback доступен через UI и API

### 6.5 Деплой по источнику

| Источник | Шаг 2 (Prepare) | Шаг 3 (Build) |
|----------|-----------------|----------------|
| Git push | `git clone --depth=1 --branch=<ref>` | Docker build с шаблоном |
| Archive | Распаковка tar.gz/zip во временную директорию | Docker build с шаблоном |
| CLI | Приём архива через API upload | Docker build с шаблоном |
| Docker image | `docker pull <image>` | Пропускается |

---

## 7. Управление конфигурацией Traefik

### 7.1 Способ интеграции

Traefik настраивается через Docker labels на контейнерах. Platform API управляет labels при создании контейнеров.

### 7.2 Пример labels для app-контейнера

```yaml
labels:
  - "traefik.enable=true"
  - "traefik.http.routers.${project_name}.rule=Host(`${domain}`)"
  - "traefik.http.routers.${project_name}.tls=true"
  - "traefik.http.routers.${project_name}.tls.certresolver=letsencrypt"
  - "traefik.http.services.${project_name}.loadbalancer.server.port=${port}"
```

При привязке нескольких доменов: `Host(\`domain1\`) || Host(\`domain2\`)`.

### 7.3 Конфигурация Traefik

```yaml
# deploy/traefik/traefik.yml
api:
  dashboard: false

entryPoints:
  web:
    address: ":80"
    http:
      redirections:
        entryPoint:
          to: websecure
          scheme: https
  websecure:
    address: ":443"

certificatesResolvers:
  letsencrypt:
    acme:
      email: "${ACME_EMAIL}"
      storage: /data/acme.json
      httpChallenge:
        entryPoint: web

providers:
  docker:
    endpoint: "unix:///var/run/docker.sock"
    exposedByDefault: false
    network: nji_proxy

log:
  level: WARN
```

---

## 8. Безопасность

### 8.1 Шифрование переменных окружения

```
Алгоритм: AES-256-GCM
Ключ: 32-байтный ключ, генерируется при установке, хранится в файле вне БД
Путь к ключу: /etc/nji/encryption.key (режим 0600, owner = nji process)

Шифрование:
  1. Генерация случайного nonce (12 байт)
  2. Шифрование value с помощью AES-256-GCM (key, nonce, plaintext)
  3. Сохранение (encrypted_value, nonce) в БД

Дешифрование:
  1. Чтение (encrypted_value, nonce) из БД
  2. Дешифрование с помощью AES-256-GCM (key, nonce, ciphertext)
```

### 8.2 Аутентификация

- **Пароли**: bcrypt с cost=12
- **Сессии**: случайный токен (32 байта), хранение в PostgreSQL, TTL = 24 часа
- **API-ключи**: SHA-256 hash в БД, plain text показывается один раз при создании

### 8.3 Изоляция контейнеров

- Контейнеры запускаются с `--security-opt=no-new-privileges`
- Запуск от непривилегированного пользователя (USER в Dockerfile)
- Read-only root filesystem (`--read-only`) + tmpfs для `/tmp`
- Capabilities: drop all, add NET_BIND_SERVICE (если нужен порт < 1024)
- Ограничение PID: `--pids-limit=256`

### 8.4 Webhook-безопасность

- GitHub: `X-Hub-Signature-256` (HMAC-SHA256 с per-project secret)
- GitLab: `X-Gitlab-Token` (сравнение с per-project secret)
- Gitea: `X-Gitea-Signature` (HMAC-SHA256)

Secret генерируется при создании проекта и отображается в UI один раз.

---

## 9. Мониторинг и логирование

### 9.1 Сбор метрик

Platform API опрашивает Docker Stats API каждые 10 сек для каждого запущенного контейнера:

| Метрика | Источник | Хранение |
|---------|----------|----------|
| CPU % | Docker Stats | In-memory ring buffer (1 час) |
| Memory usage/limit | Docker Stats | In-memory ring buffer (1 час) |
| Network RX/TX bytes | Docker Stats | In-memory ring buffer (1 час) |
| Disk read/write | Docker Stats | In-memory ring buffer (1 час) |
| Container status | Docker Inspect | Real-time |

MVP не использует внешнюю TSDB — метрики хранятся in-memory. При рестарте платформы история метрик теряется (допустимо для MVP).

### 9.2 Health Checks

```
Для каждого запущенного контейнера:
  - Интервал: 30 сек
  - Endpoint: GET http://container:PORT/
  - Таймаут: 5 сек
  - Ожидание: HTTP 2xx или 3xx

Логика автоматического рестарта:
  - 3 последовательных провала → рестарт контейнера
  - 5 рестартов за 10 минут → перевод в статус "error", отправка уведомления
```

### 9.3 Логирование

- **Логи приложений**: Docker log driver `json-file`, лимит `--log-opt max-size=50m --log-opt max-file=3`
- **Live-логи**: SSE endpoint `/api/v1/projects/{id}/logs`, читает `docker logs --follow --tail=100`
- **Логи платформы**: structured JSON на stdout (для сбора через Docker logs)
- **Логи сборки**: сохраняются в поле `deployments.build_log` (PostgreSQL TEXT)

### 9.4 Уведомления

MVP поддерживает два канала:
- **Webhook**: POST на настроенный URL с JSON payload `{ event, project, message, timestamp }`
- **Email**: через SMTP (опционально, настраивается в конфиге)

События для уведомлений:
- Деплой завершён (успех/ошибка)
- Контейнер упал и был перезапущен
- Контейнер перешёл в статус "error" (превышен лимит рестартов)

---

## 10. CLI

### 10.1 Установка

```bash
# Скачивание бинарника
curl -fsSL https://<platform-host>/cli/install.sh | sh

# Или go install
go install github.com/<user>/next_js_infra/cmd/cli@latest
```

### 10.2 Команды

```
nji login <host>                    # Авторизация (ввод API-ключа)
nji projects list                   # Список проектов
nji projects create <name>          # Создать проект
nji deploy [--project <name>]       # Деплой текущей директории
nji deploy --image <tag>            # Деплой из Docker image
nji logs <project> [--follow]       # Логи приложения
nji env set <project> KEY=VALUE     # Установить переменную
nji env list <project>              # Список переменных (без значений)
nji rollback <project> [deploy-id]  # Откат
nji status <project>                # Статус и метрики
```

### 10.3 Механика `nji deploy`

1. CLI создаёт tar.gz из текущей директории (с учётом `.gitignore` и `.njiignore`)
2. Загружает архив на `POST /api/v1/projects/{id}/deploy/upload`
3. Подписывается на SSE `/api/v1/projects/{id}/deployments/{did}/logs` для отображения прогресса
4. Показывает результат (URL, статус)

---

## 11. Конфигурация платформы

### 11.1 Файл конфигурации

```yaml
# /etc/nji/config.yml (или через env vars)

server:
  host: "0.0.0.0"
  port: 8080
  base_url: "https://nji.example.com"    # Публичный URL платформы

database:
  host: "localhost"
  port: 5432
  name: "nji"
  user: "nji"
  password: "${NJI_DB_PASSWORD}"          # Из env var
  max_connections: 20

encryption:
  key_file: "/etc/nji/encryption.key"

auth:
  session_ttl: "24h"
  bcrypt_cost: 12

docker:
  network: "nji_proxy"
  build_timeout: "10m"
  registry: ""                            # Локальный Docker, без registry

traefik:
  acme_email: "admin@example.com"
  network: "nji_proxy"

monitoring:
  health_check_interval: "30s"
  metrics_interval: "10s"
  max_restarts: 5
  restart_window: "10m"

notifications:
  webhook_url: ""                         # Опционально
  smtp:                                   # Опционально
    host: ""
    port: 587
    user: ""
    password: ""
    from: ""

deploy:
  max_image_history: 3                    # Количество images для rollback
  max_build_logs: 20                      # Количество хранимых build logs
  health_check_timeout: "60s"
  drain_timeout: "10s"                    # Время для завершения in-flight запросов
```

### 11.2 Переменные окружения

Все параметры конфигурации можно переопределить через env vars с префиксом `NJI_`:
- `NJI_SERVER_PORT=8080`
- `NJI_DATABASE_HOST=localhost`
- `NJI_DATABASE_PASSWORD=secret`
- и т.д.

Приоритет: env vars > config file > defaults.

---

## 12. Развёртывание платформы

### 12.1 Docker Compose

```yaml
# deploy/docker-compose.yml
services:
  traefik:
    image: traefik:v3.2
    restart: always
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock:ro
      - traefik-data:/data
      - ./traefik/traefik.yml:/etc/traefik/traefik.yml:ro
    networks:
      - nji_proxy

  platform:
    image: nji/platform:latest
    restart: always
    depends_on:
      - postgres
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock
      - /etc/nji:/etc/nji:ro
      - build-cache:/tmp/nji-builds
    environment:
      - NJI_DATABASE_HOST=postgres
      - NJI_DATABASE_PASSWORD=${NJI_DB_PASSWORD}
    networks:
      - nji_proxy
      - nji_internal
    labels:
      - "traefik.enable=true"
      - "traefik.http.routers.platform.rule=Host(`${NJI_HOST}`)"
      - "traefik.http.routers.platform.tls=true"
      - "traefik.http.routers.platform.tls.certresolver=letsencrypt"
      - "traefik.http.services.platform.loadbalancer.server.port=8080"

  postgres:
    image: postgres:16-alpine
    restart: always
    volumes:
      - pg-data:/var/lib/postgresql/data
    environment:
      - POSTGRES_DB=nji
      - POSTGRES_USER=nji
      - POSTGRES_PASSWORD=${NJI_DB_PASSWORD}
    networks:
      - nji_internal

volumes:
  pg-data:
  traefik-data:
  build-cache:

networks:
  nji_proxy:
    name: nji_proxy
  nji_internal:
    name: nji_internal
```

### 12.2 Установка

```bash
# 1. Клонировать репозиторий
git clone https://github.com/<user>/next_js_infra.git
cd next_js_infra/deploy

# 2. Сгенерировать ключ шифрования
mkdir -p /etc/nji
openssl rand -out /etc/nji/encryption.key 32
chmod 600 /etc/nji/encryption.key

# 3. Настроить .env
cp .env.example .env
# Отредактировать NJI_DB_PASSWORD, NJI_HOST, ACME_EMAIL

# 4. Запустить
docker compose up -d

# 5. Создать admin-пользователя
docker compose exec platform nji-admin create-user \
  --email admin@example.com \
  --password <password>
```

---

## 13. Маппинг требований

Трассировка: каждое функциональное требование из бизнес-документа покрыто конкретным техническим решением.

| BR ID | Бизнес-требование | Техническое решение |
|-------|-------------------|---------------------|
| FR-1.1 | CRUD проектов через UI | REST API + Web UI (раздел 5.2, 3) |
| FR-1.2 | Привязка домена | Таблица `domains`, Traefik labels (раздел 4.1, 7) |
| FR-1.3 | Env vars с шифрованием | AES-256-GCM, таблица `env_vars` (раздел 4.1, 8.1) |
| FR-1.4 | Изоляция БД на проект | PostgreSQL schemas (раздел 4) |
| FR-1.5 | История деплоев | Таблица `deployments` + API (раздел 4.1, 5.2) |
| FR-2.1 | Git push деплой | Webhooks + git clone + Docker build (раздел 6) |
| FR-2.2 | Upload архива | API upload endpoint (раздел 5.2, 6.5) |
| FR-2.3 | CLI деплой | CLI `nji deploy` (раздел 10) |
| FR-2.4 | Docker image деплой | Docker pull (раздел 6.5) |
| FR-2.5 | Автоматический билд | Multi-stage Dockerfile (раздел 6.2) |
| FR-2.6 | Zero-downtime | Rolling update через Traefik labels (раздел 6.3) |
| FR-2.7 | Rollback | Хранение N images, re-deploy (раздел 6.4) |
| FR-3.1 | Docker-контейнеры | Docker Engine API (раздел 2) |
| FR-3.2 | Лимиты ресурсов | `--cpus`, `--memory` при создании контейнера (раздел 4.1) |
| FR-3.3 | Изоляция сети | Отдельные Docker networks (раздел 2.3) |
| FR-3.4 | Persistent volumes | Docker named volumes (раздел 12.1) |
| FR-4.1 | Let's Encrypt | Traefik ACME resolver (раздел 7.3) |
| FR-4.2 | Автопродление SSL | Traefik автоматически (раздел 7.3) |
| FR-4.4 | Несколько доменов | Таблица `domains`, Host rule с OR (раздел 7.2) |
| FR-4.5 | Reverse proxy | Traefik с Docker provider (раздел 7) |
| FR-5.1 | Live-логи | SSE endpoint, docker logs --follow (раздел 9.3) |
| FR-5.2 | Метрики | Docker Stats API, in-memory ring buffer (раздел 9.1) |
| FR-5.3 | Health checks | HTTP polling + auto-restart (раздел 9.2) |
| FR-5.4 | Уведомления | Webhook + SMTP (раздел 9.4) |
| FR-5.6 | Ротация логов | Docker log driver limits (раздел 9.3) |
| FR-6.1 | Auth для UI | Session-based auth (раздел 5.1, 8.2) |
| FR-6.2 | API-ключи | Bearer token auth (раздел 5.1, 8.2) |

---

## 14. Ограничения и допущения

1. **Single-node**: MVP работает на одном сервере. Multi-node — Phase 3
2. **Docker only**: контейнеризация только через Docker (не Podman, не containerd напрямую)
3. **Next.js only**: шаблон сборки оптимизирован для Next.js. Другие фреймворки — вне scope
4. **Нет встроенного DNS**: пользователь сам настраивает DNS-записи (A-запись на IP сервера)
5. **Нет встроенной БД для приложений**: платформа не предоставляет managed PostgreSQL для app. Приложения используют свои БД (через env vars)
6. **Без внешнего registry**: Docker images хранятся локально на сервере
