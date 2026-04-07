# Next.js Infrastructure Platform — Задачи

> На основе: [TECHNICAL_SPEC.md](./TECHNICAL_SPEC.md)
> Статусы: `pending` | `in_progress` | `done` | `blocked`

---

## Фаза 0: Инициализация проекта

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| 0.1 | Инициализация Go-модуля (`go mod init`), создание структуры директорий (`cmd/`, `internal/`, `web/`, `deploy/`, `templates/`) | — | `done` |
| 0.2 | Создание Makefile (build, test, lint, dev, migrate, docker-up/down) | 0.1 | `done` |
| 0.3 | Настройка линтера (golangci-lint config) | 0.1 | `done` |
| 0.4 | Создание Dockerfile платформы (`deploy/Dockerfile`) | 0.1 | `done` |
| 0.5 | Создание `deploy/docker-compose.yml` (Traefik + PostgreSQL + Platform) | 0.4 | `done` |
| 0.6 | Конфигурация Traefik (`deploy/traefik/traefik.yml`) | 0.5 | `done` |
| 0.7 | Создание `.env.example` для docker-compose | 0.5 | `done` |

---

## Фаза 1: Ядро платформы

### 1A. Конфигурация и запуск

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| 1.1 | Модуль конфигурации (`internal/config/config.go`): парсинг YAML + env vars с префиксом `NJI_`, значения по умолчанию | 0.1 | `done` |
| 1.2 | Точка входа сервера (`cmd/server/main.go`): загрузка конфигурации, инициализация зависимостей, graceful shutdown | 1.1 | `done` |
| 1.3 | HTTP-роутер (`internal/api/router.go`): chi router, подключение middleware, группировка маршрутов | 1.2 | `done` |
| 1.4 | Middleware логирования (`internal/api/middleware/logging.go`): structured JSON логи (method, path, status, duration) | 1.3 | `done` |

### 1B. База данных

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| 1.5 | Подключение к PostgreSQL: пул соединений, health check при старте | 1.1 | `done` |
| 1.6 | Миграции goose: таблица `users` | 1.5 | `done` |
| 1.7 | Миграции goose: таблица `api_keys` | 1.6 | `done` |
| 1.8 | Миграции goose: таблица `projects` | 1.6 | `done` |
| 1.9 | Миграции goose: таблица `domains` | 1.8 | `done` |
| 1.10 | Миграции goose: таблица `env_vars` | 1.8 | `done` |
| 1.11 | Миграции goose: таблица `deployments` + индексы | 1.8 | `done` |

### 1C. Domain-модели

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| 1.12 | Domain-сущность `User` (`internal/domain/user.go`) | 0.1 | `done` |
| 1.13 | Domain-сущность `Project` (`internal/domain/project.go`) | 0.1 | `done` |
| 1.14 | Domain-сущность `Deployment` (`internal/domain/deployment.go`) | 0.1 | `done` |
| 1.15 | Domain-сущность `EnvVar` (`internal/domain/envvar.go`) | 0.1 | `done` |
| 1.16 | Domain-сущность `Domain` (`internal/domain/domain.go`) | 0.1 | `done` |

### 1D. Криптография

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| 1.17 | Модуль шифрования (`internal/crypto/aes.go`): AES-256-GCM encrypt/decrypt, загрузка ключа из файла | 0.1 | `done` |
| 1.18 | Тесты для модуля шифрования | 1.17 | `done` |

---

## Фаза 2: Аутентификация и управление пользователями

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| 2.1 | Repository: CRUD для `users` (sqlc-запросы + Go-обёртка) | 1.6, 1.12 | `done` |
| 2.2 | Repository: CRUD для `api_keys` | 1.7, 1.12 | `done` |
| 2.3 | Repository: CRUD для `sessions` (или in-memory store) | 1.5 | `done` |
| 2.4 | Service: `AuthService` — login (bcrypt verify), создание сессии, валидация сессии | 2.1, 2.3 | `done` |
| 2.5 | Service: `AuthService` — создание/отзыв API-ключей, валидация по prefix + SHA-256 | 2.2, 2.4 | `done` |
| 2.6 | Middleware аутентификации (`internal/api/middleware/auth.go`): session cookie + Bearer token | 2.4, 2.5 | `done` |
| 2.7 | Middleware rate limiting (`internal/api/middleware/ratelimit.go`): sliding window per IP/user | 1.3 | `done` |
| 2.8 | Handlers: `POST /api/auth/login`, `POST /api/auth/logout`, `GET /api/auth/me` | 2.4, 2.6 | `done` |
| 2.9 | Handlers: `GET/POST/DELETE /api/v1/api-keys` | 2.5, 2.6 | `done` |
| 2.10 | CLI-команда `nji-admin create-user` для начальной настройки | 2.1 | `done` |
| 2.11 | Тесты: аутентификация (login, session, API key validation) | 2.8, 2.9 | `done` |

---

## Фаза 3: Управление проектами

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| 3.1 | Repository: CRUD для `projects` (sqlc-запросы) | 1.8, 1.13 | `done` |
| 3.2 | Service: `ProjectService` — создание (генерация slug, webhook secret), обновление, удаление (каскад) | 3.1 | `done` |
| 3.3 | Handlers: `GET/POST /api/v1/projects`, `GET/PATCH/DELETE /api/v1/projects/{id}` | 3.2, 2.6 | `done` |
| 3.4 | Валидация входных данных проектов (имя, порт, лимиты ресурсов) | 3.3 | `done` |
| 3.5 | Тесты: CRUD проектов через API | 3.4 | `done` |

---

## Фаза 4: Переменные окружения

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| 4.1 | Repository: CRUD для `env_vars` (с шифрованием/дешифрованием через crypto-модуль) | 1.10, 1.15, 1.17 | `done` |
| 4.2 | Service: `EnvVarService` — bulk-обновление, получение ключей (без значений), дешифрование для деплоя | 4.1 | `done` |
| 4.3 | Handlers: `GET/PUT /api/v1/projects/{id}/env`, `DELETE /api/v1/projects/{id}/env/{key}` | 4.2, 2.6 | `done` |
| 4.4 | Тесты: шифрование/дешифрование env vars, API endpoints | 4.3 | `done` |

---

## Фаза 5: Управление доменами

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| 5.1 | Repository: CRUD для `domains` | 1.9, 1.16 | `done` |
| 5.2 | Модуль Traefik (`internal/proxy/traefik.go`): генерация Docker labels для маршрутизации, формирование Host rule с OR для нескольких доменов | 0.1 | `done` |
| 5.3 | Service: `DomainService` — привязка/отвязка домена, обновление Traefik labels на контейнере | 5.1, 5.2 | `done` |
| 5.4 | Handlers: `GET/POST/DELETE /api/v1/projects/{id}/domains` | 5.3, 2.6 | `done` |
| 5.5 | Тесты: привязка доменов, генерация Traefik labels | 5.4 | `done` |

---

## Фаза 6: Docker-интеграция

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| 6.1 | Docker-клиент (`internal/docker/client.go`): инициализация Go SDK клиента, проверка подключения | 1.1 | `done` |
| 6.2 | Управление сетями (`internal/docker/network.go`): создание/удаление `nji_proxy`, `nji_proj_<id>` | 6.1 | `done` |
| 6.3 | Сборка образов (`internal/docker/builder.go`): рендеринг шаблона Dockerfile, `docker build` с контекстом, streaming логов сборки | 6.1 | `done` |
| 6.4 | Шаблон `templates/nextjs.Dockerfile` (multi-stage: deps → build → runner) | 0.1 | `done` |
| 6.5 | Управление контейнерами (`internal/docker/container.go`): создание с labels/limits/security opts, запуск, остановка, удаление, переименование | 6.1 | `done` |
| 6.6 | Получение логов контейнера (stdout/stderr, follow mode) | 6.5 | `done` |
| 6.7 | Получение метрик контейнера (Docker Stats API) | 6.5 | `done` |
| 6.8 | Тесты: Docker-клиент (integration tests с Docker) | 6.5 | `done` |

---

## Фаза 7: Пайплайн деплоя

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| 7.1 | Repository: CRUD для `deployments` | 1.11, 1.14 | `done` |
| 7.2 | Service: `DeployService` — оркестрация пайплайна (validate → prepare → build → deploy → health check → switch → cleanup) | 7.1, 6.3, 6.5, 5.2, 4.2 | `done` |
| 7.3 | Шаг Prepare: git clone (для source=git) | 7.2 | `done` |
| 7.4 | Шаг Prepare: распаковка архива (для source=archive/cli) | 7.2 | `done` |
| 7.5 | Шаг Prepare: docker pull (для source=image) | 7.2 | `done` |
| 7.6 | Шаг Build: запуск Docker build с шаблоном, streaming логов, сохранение build_log | 7.2, 6.3, 6.4 | `done` |
| 7.7 | Шаг Deploy: запуск нового контейнера с суффиксом `-new`, передача env vars, labels, limits | 7.2, 6.5 | `done` |
| 7.8 | Шаг Health Check: HTTP polling (таймаут 60с, интервал 2с), ожидание 2xx/3xx | 7.7 | `done` |
| 7.9 | Шаг Switch: обновление Traefik labels на новом контейнере, удаление со старого, drain 10с | 7.8, 5.2 | `done` |
| 7.10 | Шаг Cleanup: остановка/удаление старого контейнера, ротация images (хранить 3 последних) | 7.9 | `done` |
| 7.11 | Rollback: деплой из сохранённого image (пропуск prepare + build) | 7.2, 7.1 | `done` |
| 7.12 | Handlers: `POST /api/v1/projects/{id}/deploy`, `POST .../deploy/upload` | 7.2, 2.6 | `done` |
| 7.13 | Handlers: `GET /api/v1/projects/{id}/deployments`, `GET .../deployments/{did}`, `GET .../deployments/{did}/logs` | 7.1, 2.6 | `done` |
| 7.14 | Handler: `POST /api/v1/projects/{id}/deployments/{did}/rollback` | 7.11, 2.6 | `done` |
| 7.15 | Тесты: пайплайн деплоя (unit + integration) | 7.14 | `done` |

---

## Фаза 8: Webhooks

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| 8.1 | Handler: `POST /api/webhooks/github` — верификация HMAC-SHA256 (`X-Hub-Signature-256`), парсинг push event, запуск деплоя | 7.2, 3.1 | `done` |
| 8.2 | Handler: `POST /api/webhooks/gitlab` — верификация токена (`X-Gitlab-Token`), парсинг push event | 7.2, 3.1 | `done` |
| 8.3 | Handler: `POST /api/webhooks/gitea` — верификация HMAC (`X-Gitea-Signature`), парсинг push event | 7.2, 3.1 | `done` |
| 8.4 | Тесты: webhook signature verification, парсинг payload | 8.3 | `done` |

---

## Фаза 9: Мониторинг и уведомления

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| 9.1 | Collector (`internal/monitor/collector.go`): фоновый сбор метрик через Docker Stats API, in-memory ring buffer (1 час, интервал 10с) | 6.7 | `done` |
| 9.2 | Health checker (`internal/monitor/healthcheck.go`): фоновый HTTP polling (интервал 30с), логика авторестарта (3 провала → restart, 5 restarts/10min → error) | 6.5 | `done` |
| 9.3 | Notifier (`internal/monitor/notifier.go`): отправка webhook (POST JSON) и email (SMTP) уведомлений | 1.1 | `done` |
| 9.4 | Интеграция notifier с health checker (уведомление при error) и deploy service (уведомление при завершении) | 9.2, 9.3, 7.2 | `done` |
| 9.5 | Handlers: `GET /api/v1/projects/{id}/logs` (SSE, docker logs --follow) | 6.6, 2.6 | `done` |
| 9.6 | Handlers: `GET /api/v1/projects/{id}/metrics` (текущие CPU/RAM/Net из ring buffer) | 9.1, 2.6 | `done` |
| 9.7 | Handlers: `GET /api/v1/projects/{id}/health`, `GET /api/v1/system/health` | 9.2, 2.6 | `done` |
| 9.8 | Тесты: сбор метрик, health check логика, уведомления | 9.7 | `done` |

---

## Фаза 10: CLI

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| 10.1 | Скаффолдинг CLI (`cmd/cli/main.go`): cobra root command, конфигурация (хранение host + API key в `~/.nji/config.json`) | 0.1 | `done` |
| 10.2 | Команда `nji login <host>` — ввод API-ключа, проверка через `GET /api/auth/me`, сохранение | 10.1, 2.8 | `done` |
| 10.3 | Команда `nji projects list` / `nji projects create <name>` | 10.1, 3.3 | `done` |
| 10.4 | Команда `nji deploy` — создание tar.gz (с учётом `.gitignore` + `.njiignore`), upload, отображение прогресса через SSE | 10.1, 7.12 | `done` |
| 10.5 | Команда `nji deploy --image <tag>` | 10.4 | `done` |
| 10.6 | Команда `nji logs <project> [--follow]` | 10.1, 9.5 | `done` |
| 10.7 | Команда `nji env set/list <project>` | 10.1, 4.3 | `done` |
| 10.8 | Команда `nji rollback <project> [deploy-id]` | 10.1, 7.14 | `done` |
| 10.9 | Команда `nji status <project>` — статус + метрики | 10.1, 9.6, 9.7 | `done` |
| 10.10 | Тесты CLI | 10.9 | `done` |

---

## Фаза 11: Web UI

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| 11.1 | Инициализация React + Vite проекта (`web/`), настройка TypeScript, Tailwind CSS | 0.1 | `done` |
| 11.2 | Страница логина | 11.1, 2.8 | `done` |
| 11.3 | Layout: sidebar навигация, header с user info | 11.2 | `done` |
| 11.4 | Страница списка проектов (карточки с статусом) | 11.3, 3.3 | `done` |
| 11.5 | Страница создания проекта (форма) | 11.3, 3.3 | `done` |
| 11.6 | Страница проекта — вкладка Overview (статус, домены, последний деплой) | 11.3, 3.3, 5.4 | `done` |
| 11.7 | Страница проекта — вкладка Deployments (список, кнопка rollback) | 11.6, 7.13 | `done` |
| 11.8 | Страница проекта — вкладка Environment Variables (список, добавление, удаление) | 11.6, 4.3 | `done` |
| 11.9 | Страница проекта — вкладка Domains (список, добавление, удаление) | 11.6, 5.4 | `done` |
| 11.10 | Страница проекта — вкладка Logs (live SSE-поток) | 11.6, 9.5 | `done` |
| 11.11 | Страница проекта — вкладка Metrics (CPU/RAM текущие значения) | 11.6, 9.6 | `done` |
| 11.12 | Страница Settings (профиль, API-ключи) | 11.3, 2.9 | `done` |
| 11.13 | Деплой UI — кнопка upload архива | 11.7, 7.12 | `done` |
| 11.14 | Настройка embed.FS: встраивание собранного `web/dist` в Go бинарник | 11.13, 1.3 | `done` |
| 11.15 | Тесты UI (базовые e2e) | 11.14 | `done` |

---

## Фаза 12: Финализация и интеграция

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| 12.1 | Сборка единого бинарника (Go + embedded UI) | 11.14 | `done` |
| 12.2 | Docker image платформы (multi-stage: build UI → build Go → minimal runtime) | 12.1, 0.4 | `done` |
| 12.3 | Скрипт первоначальной установки (`install.sh`: проверка Docker, создание encryption key, генерация .env, docker compose up) | 12.2, 0.5 | `done` |
| 12.4 | End-to-end тестирование: полный цикл (установка → создание проекта → деплой → проверка маршрутизации → rollback) | 12.2 | `done` |
| 12.5 | Нагрузочное тестирование: проверка NFR (overhead proxy < 10ms, потребление RAM < 512MB idle) | 12.2 | `done` |
| 12.6 | Документация: README.md (установка, быстрый старт, конфигурация) | 12.2 | `done` |

---

## Граф зависимостей (критический путь)

```
Фаза 0 (scaffold)
    │
    ├─► Фаза 1A (config, server, router)
    │       │
    │       ├─► Фаза 1B (database, migrations)
    │       │       │
    │       │       ├─► Фаза 2 (auth) ─────────────────────────┐
    │       │       ├─► Фаза 3 (projects) ──────────────────────┤
    │       │       ├─► Фаза 4 (env vars) ──────────────────────┤
    │       │       └─► Фаза 5 (domains) ───────────────────────┤
    │       │                                                    │
    │       └─► Фаза 6 (Docker integration) ────────────────────┤
    │                                                            │
    │                                                            ▼
    │                                                     Фаза 7 (deploy pipeline)
    │                                                            │
    │                                                     ┌──────┼──────┐
    │                                                     ▼      ▼      ▼
    │                                               Фаза 8   Фаза 9  Фаза 10
    │                                             (webhooks)(monitor) (CLI)
    │                                                     │      │      │
    ├─► Фаза 11 (Web UI) ◄──────────────────────────────┴──────┴──────┘
    │       │
    │       ▼
    └─► Фаза 12 (финализация)
```

**Критический путь**: 0 → 1A → 1B → 2 → 3 → 7 → 12

**Параллельные ветки**:
- Фазы 1C (domain models) и 1D (crypto) — можно начинать сразу после 0
- Фазы 3, 4, 5 — можно параллелить после фазы 2
- Фаза 6 — можно параллелить с фазами 2-5
- Фазы 8, 9, 10 — можно параллелить после фазы 7
- Фаза 11 — можно начинать после фазы 0, но зависит от готовых API

---

## Фаза 13: Production deployment и багфиксы

> Задачи выявлены и решены в процессе production-деплоя на 213.165.209.49

| # | Задача | Статус |
|---|--------|--------|
| 13.1 | Исправление маршрутов: `/api/auth/*` → `/api/v1/auth/*` (единообразие) | `done` |
| 13.2 | Исправление конфликта chi-роутов `{id}` vs `{projectID}` — объединение в `r.Route` | `done` |
| 13.3 | Исправление API клиента (web): распаковка `{ data }` wrapper в `request()` | `done` |
| 13.4 | Исправление всех list-компонентов: `data.xxx` → прямой массив | `done` |
| 13.5 | Исправление `deployed_by` NULL UUID: `nil` вместо пустой строки + `scanDeployment` хелпер | `done` |
| 13.6 | Исправление `memory_limit` default: 512 → 536870912 (байты) | `done` |
| 13.7 | Убрать `PortBindings` из app-контейнеров (трафик только через Traefik network) | `done` |
| 13.8 | Добавить tmpfs `/app/.next/cache` для read-only rootfs | `done` |
| 13.9 | Шаблон Dockerfile: автоинъекция `output: "standalone"` в next.config | `done` |
| 13.10 | Исправление SSE логов: `http.NewResponseController` вместо `http.Flusher` cast | `done` |
| 13.11 | MetricsPanel: fallback на `docker.Stats()` + safe defaults для `null` метрик | `done` |
| 13.12 | CLI: `ResolveProjectID` — резолвинг имени проекта в UUID | `done` |
| 13.13 | CLI: увеличение HTTP timeout до 10 мин, исключение `node_modules` из архива | `done` |
| 13.14 | CLI: исправление multipart field name `archive` → `file` | `done` |
| 13.15 | DeploymentsList: добавлена панель деплоя (upload, git, image) | `done` |
| 13.16 | Settings: исправление API-ключей (`data.key` вместо `data.token`) | `done` |

---

## Фаза 14: Operations и инфраструктура

| # | Задача | Статус |
|---|--------|--------|
| 14.1 | Ops-агент (`.claude/agents/ops.md`): протоколы деплоя, диагностики, обслуживания | `done` |
| 14.2 | `ops/deploy.sh`: установка, обновление, откат, удаление, systemd, cron | `done` |
| 14.3 | `ops/health.sh`: диагностика всех компонентов, SSL, логи, очистка | `done` |
| 14.4 | `ops/monitor.sh`: cron-мониторинг с уведомлениями и cooldown | `done` |
| 14.5 | `ops/backup.sh`: авто/ручные бэкапы, ротация, восстановление | `done` |
| 14.6 | `ops/RUNBOOK.md`: операционный справочник | `done` |
| 14.7 | Production deploy на 213.165.209.49 (HTTP → HTTPS с Let's Encrypt) | `done` |
| 14.8 | Технические домены `<slug>.lp.ag-media.ru` — автосоздание при создании проекта | `done` |

---

## Сводка

| Фаза | Задач | Done | Описание |
|------|-------|------|----------|
| 0 | 7 | 7 | Инициализация проекта |
| 1 | 18 | 18 | Ядро: config, DB, domain, crypto |
| 2 | 11 | 11 | Аутентификация |
| 3 | 5 | 5 | Управление проектами |
| 4 | 4 | 4 | Переменные окружения |
| 5 | 5 | 5 | Управление доменами |
| 6 | 8 | 8 | Docker-интеграция |
| 7 | 15 | 15 | Пайплайн деплоя |
| 8 | 4 | 4 | Webhooks |
| 9 | 8 | 8 | Мониторинг и уведомления |
| 10 | 10 | 10 | CLI |
| 11 | 15 | 15 | Web UI |
| 12 | 6 | 6 | Финализация |
| 13 | 16 | 16 | Production багфиксы |
| 14 | 8 | 8 | Operations и инфраструктура |
| **Итого** | **140** | **140** | **100% выполнено** |
