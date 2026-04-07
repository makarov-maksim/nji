# Модуль «Заявки» (Leads) — Техническое задание

> Версия: 1.0 | Дата: 2026-03-23
> На основе: [LEADS_BUSINESS_REQUIREMENTS.md](./LEADS_BUSINESS_REQUIREMENTS.md)
> Платформа: [TECHNICAL_SPEC.md](./TECHNICAL_SPEC.md)

---

## 1. Обзор модуля

### 1.1 Назначение

Модуль Leads расширяет платформу `next_js_infra` функциональностью сбора заявок с лендингов. Заявки поступают через публичный API (без аутентификации, с CORS и rate limiting), хранятся в PostgreSQL, просматриваются и экспортируются через admin-панель.

### 1.2 Границы модуля

Модуль добавляет:
- Таблицу `leads` в схему `platform`
- Публичный API-endpoint (без auth)
- Административные API-endpoints (с auth)
- JS SDK (статический файл, отдаваемый платформой)
- CORS-middleware для публичных маршрутов
- Компоненты Web UI для просмотра и экспорта заявок

Модуль НЕ затрагивает:
- Пайплайн деплоя
- Docker-интеграцию
- Существующие API-endpoints

---

## 2. Схема базы данных

### 2.1 Таблица `leads`

```sql
CREATE TABLE leads (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name            VARCHAR(255) NOT NULL,
    phone           VARCHAR(50) NOT NULL,
    custom_fields   JSONB DEFAULT '{}',
    utm_source      VARCHAR(255),
    utm_medium      VARCHAR(255),
    utm_campaign    VARCHAR(255),
    utm_term        VARCHAR(255),
    utm_content     VARCHAR(255),
    ip_address      VARCHAR(45),                -- IPv4 или IPv6
    user_agent      VARCHAR(500),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Индексы
CREATE INDEX idx_leads_project_id ON leads(project_id);
CREATE INDEX idx_leads_created_at ON leads(created_at DESC);
CREATE INDEX idx_leads_project_created ON leads(project_id, created_at DESC);
```

### 2.2 Миграция

Файл: `internal/repository/migrations/XXXXXX_create_leads.sql`

```sql
-- +goose Up
CREATE TABLE leads (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name            VARCHAR(255) NOT NULL,
    phone           VARCHAR(50) NOT NULL,
    custom_fields   JSONB DEFAULT '{}',
    utm_source      VARCHAR(255),
    utm_medium      VARCHAR(255),
    utm_campaign    VARCHAR(255),
    utm_term        VARCHAR(255),
    utm_content     VARCHAR(255),
    ip_address      VARCHAR(45),
    user_agent      VARCHAR(500),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_leads_project_id ON leads(project_id);
CREATE INDEX idx_leads_created_at ON leads(created_at DESC);
CREATE INDEX idx_leads_project_created ON leads(project_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS leads;
```

### 2.3 Жизненный цикл данных

- При удалении проекта — каскадное удаление всех связанных заявок (`ON DELETE CASCADE`)
- Автоочистка заявок старше 1 года — Post-MVP (добавится как cron-задача)
- JSONB `custom_fields` не индексируется (поиск по кастомным полям не требуется в MVP)

---

## 3. Domain-модель

### 3.1 Сущность Lead

Файл: `internal/domain/lead.go`

```go
package domain

import (
    "encoding/json"
    "time"

    "github.com/google/uuid"
)

type Lead struct {
    ID           uuid.UUID        `json:"id"`
    ProjectID    uuid.UUID        `json:"project_id"`
    Name         string           `json:"name"`
    Phone        string           `json:"phone"`
    CustomFields json.RawMessage  `json:"custom_fields,omitempty"`
    UTMSource    string           `json:"utm_source,omitempty"`
    UTMMedium    string           `json:"utm_medium,omitempty"`
    UTMCampaign  string           `json:"utm_campaign,omitempty"`
    UTMTerm      string           `json:"utm_term,omitempty"`
    UTMContent   string           `json:"utm_content,omitempty"`
    IPAddress    string           `json:"ip_address,omitempty"`
    UserAgent    string           `json:"user_agent,omitempty"`
    CreatedAt    time.Time        `json:"created_at"`
}
```

### 3.2 DTO для приёма заявки

```go
// PublicLeadRequest — тело запроса от лендинга (публичный endpoint)
type PublicLeadRequest struct {
    Project      string           `json:"project"`                    // slug проекта
    Name         string           `json:"name"`
    Phone        string           `json:"phone"`
    CustomFields json.RawMessage  `json:"custom_fields,omitempty"`
    UTMSource    string           `json:"utm_source,omitempty"`
    UTMMedium    string           `json:"utm_medium,omitempty"`
    UTMCampaign  string           `json:"utm_campaign,omitempty"`
    UTMTerm      string           `json:"utm_term,omitempty"`
    UTMContent   string           `json:"utm_content,omitempty"`
}
```

---

## 4. API endpoints

### 4.1 Публичный endpoint (без аутентификации)

| Метод | Путь | Описание | Auth | CORS | Rate Limit |
|-------|------|----------|------|------|------------|
| POST | /api/v1/public/leads | Приём заявки с лендинга | — | Allow all origins | 5 req/sec per IP |
| OPTIONS | /api/v1/public/leads | CORS preflight | — | Allow all origins | — |

#### POST /api/v1/public/leads

**Request Body:**
```json
{
  "project": "my-landing",
  "name": "Иван Петров",
  "phone": "+7 999 123-45-67",
  "custom_fields": {
    "email": "ivan@example.com",
    "message": "Хочу заказать"
  },
  "utm_source": "google",
  "utm_medium": "cpc",
  "utm_campaign": "spring_sale"
}
```

**Response 201:**
```json
{
  "data": {
    "id": "a1b2c3d4-...",
    "status": "created"
  }
}
```

**Ошибки:**
- `400` — отсутствуют обязательные поля (project, name, phone)
- `404` — проект с указанным slug не найден
- `422` — невалидные данные (слишком длинное имя, custom_fields > 10KB)
- `429` — превышен rate limit

**Автоматически заполняемые поля:**
- `ip_address` — из заголовков `X-Forwarded-For`, `X-Real-IP` или `RemoteAddr`
- `user_agent` — из заголовка `User-Agent`

### 4.2 Административные endpoints (требуется аутентификация)

| Метод | Путь | Описание | Auth |
|-------|------|----------|------|
| GET | /api/v1/leads | Список заявок (с фильтрацией и пагинацией) | Any |
| GET | /api/v1/leads/{id} | Детализация заявки | Any |
| DELETE | /api/v1/leads/{id} | Удаление заявки | Any |
| GET | /api/v1/leads/count | Количество заявок (с фильтрацией) | Any |
| GET | /api/v1/leads/export | Экспорт заявок в CSV | Any |

#### GET /api/v1/leads

**Query Parameters:**
| Параметр | Тип | Описание | По умолчанию |
|----------|-----|----------|-------------|
| project_id | UUID | Фильтр по проекту | — (все проекты) |
| date_from | ISO 8601 | Начало диапазона дат | — |
| date_to | ISO 8601 | Конец диапазона дат | — |
| page | int | Номер страницы | 1 |
| per_page | int | Записей на странице (max 100) | 20 |

**Response 200:**
```json
{
  "data": [
    {
      "id": "a1b2c3d4-...",
      "project_id": "e5f6g7h8-...",
      "name": "Иван Петров",
      "phone": "+7 999 123-45-67",
      "custom_fields": { "email": "ivan@example.com" },
      "utm_source": "google",
      "utm_medium": "cpc",
      "utm_campaign": "spring_sale",
      "utm_term": "",
      "utm_content": "",
      "ip_address": "192.168.1.1",
      "user_agent": "Mozilla/5.0 ...",
      "created_at": "2026-03-23T12:00:00Z"
    }
  ],
  "meta": {
    "total": 142,
    "page": 1,
    "per_page": 20
  }
}
```

#### GET /api/v1/leads/{id}

**Response 200:**
```json
{
  "data": {
    "id": "a1b2c3d4-...",
    "project_id": "e5f6g7h8-...",
    "name": "Иван Петров",
    "phone": "+7 999 123-45-67",
    "custom_fields": { "email": "ivan@example.com", "message": "Хочу заказать" },
    "utm_source": "google",
    "utm_medium": "cpc",
    "utm_campaign": "spring_sale",
    "utm_term": "",
    "utm_content": "",
    "ip_address": "192.168.1.1",
    "user_agent": "Mozilla/5.0 ...",
    "created_at": "2026-03-23T12:00:00Z"
  }
}
```

#### DELETE /api/v1/leads/{id}

**Response 204:** No Content

#### GET /api/v1/leads/count

**Query Parameters:** `project_id`, `date_from`, `date_to` (аналогично GET /leads)

**Response 200:**
```json
{
  "data": {
    "count": 142
  }
}
```

#### GET /api/v1/leads/export

**Query Parameters:** `project_id`, `date_from`, `date_to` (аналогично GET /leads)

**Response 200:**
- `Content-Type: text/csv; charset=utf-8`
- `Content-Disposition: attachment; filename="leads_export_2026-03-23.csv"`
- BOM (`\xEF\xBB\xBF`) в начале файла для корректного открытия в Excel

**Формат CSV:**
```csv
ID,Проект,Имя,Телефон,UTM Source,UTM Medium,UTM Campaign,UTM Term,UTM Content,IP,User Agent,Дата,Кастомные поля
a1b2c3d4-...,my-landing,Иван Петров,+7 999 123-45-67,google,cpc,spring_sale,,,,Mozilla/5.0 ...,2026-03-23 12:00:00,"{""email"":""ivan@example.com""}"
```

---

## 5. JS SDK

### 5.1 Подключение

Скрипт отдаётся платформой как статический файл: `GET /js/leads.js`

```html
<script
  src="https://lp.ag-media.ru/js/leads.js"
  data-project="my-landing"
  defer
></script>
```

### 5.2 Спецификация

Файл: `web/public/js/leads.js` (встраивается в бинарник через embed.FS)

**Инициализация:**
1. Скрипт при загрузке читает атрибут `data-project` со своего `<script>` тега
2. Парсит UTM-метки из `window.location.search`
3. Находит все формы на странице с атрибутом `data-form="lead"`
4. На каждую форму навешивает обработчик `submit`

**Перехват формы:**
1. `event.preventDefault()` — предотвращение стандартной отправки
2. Сбор данных из полей формы: `name`, `phone`, остальные поля → `custom_fields`
3. Добавление UTM-меток (из URL) к данным
4. Отправка POST-запроса на `https://lp.ag-media.ru/api/v1/public/leads`
5. Обработка ответа:
   - **Успех (201)**: вызов `window.NJILeads.onSuccess(response)`, добавление CSS-класса `nji-lead-success` на форму, показ сообщения "Заявка отправлена"
   - **Ошибка**: вызов `window.NJILeads.onError(error)`, добавление CSS-класса `nji-lead-error` на форму, показ сообщения об ошибке

**Парсинг UTM:**
```javascript
// Автоматически извлекаются из URL:
// ?utm_source=google&utm_medium=cpc&utm_campaign=spring&utm_term=buy&utm_content=banner
```

**Кастомизация:**
```html
<!-- Форма с атрибутом data-form="lead" перехватывается автоматически -->
<form data-form="lead">
  <input name="name" required />
  <input name="phone" required />
  <input name="email" />
  <textarea name="message"></textarea>
  <button type="submit">Отправить</button>
</form>

<script>
// Опционально: пользовательские callback-и
window.NJILeads = {
  onSuccess: function(response) {
    console.log('Заявка отправлена:', response);
    // свой код — редирект, показ попапа и т.д.
  },
  onError: function(error) {
    console.error('Ошибка:', error);
  }
};
</script>
```

**Определение API URL:**
- SDK определяет base URL из атрибута `src` своего `<script>` тега (отрезает `/js/leads.js`)
- Это позволяет работать на любом домене платформы без хардкода

### 5.3 Размер и зависимости

- Vanilla JavaScript, без зависимостей
- Целевой размер: < 5 KB (minified)
- Совместимость: ES2015+ (modern browsers)

---

## 6. Repository layer

Файл: `internal/repository/lead_repo.go`

### 6.1 Интерфейс

```go
type LeadRepository interface {
    Create(ctx context.Context, lead *domain.Lead) error
    GetByID(ctx context.Context, id uuid.UUID) (*domain.Lead, error)
    ListByProject(ctx context.Context, params LeadListParams) ([]*domain.Lead, int, error)
    Delete(ctx context.Context, id uuid.UUID) error
    CountByProject(ctx context.Context, params LeadCountParams) (int, error)
    ListForExport(ctx context.Context, params LeadExportParams) ([]*domain.Lead, error)
}

type LeadListParams struct {
    ProjectID *uuid.UUID
    DateFrom  *time.Time
    DateTo    *time.Time
    Page      int
    PerPage   int
}

type LeadCountParams struct {
    ProjectID *uuid.UUID
    DateFrom  *time.Time
    DateTo    *time.Time
}

type LeadExportParams struct {
    ProjectID *uuid.UUID
    DateFrom  *time.Time
    DateTo    *time.Time
}
```

### 6.2 SQL-запросы

**Create:**
```sql
INSERT INTO leads (project_id, name, phone, custom_fields, utm_source, utm_medium, utm_campaign, utm_term, utm_content, ip_address, user_agent)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING id, created_at;
```

**GetByID:**
```sql
SELECT id, project_id, name, phone, custom_fields, utm_source, utm_medium, utm_campaign, utm_term, utm_content, ip_address, user_agent, created_at
FROM leads WHERE id = $1;
```

**ListByProject (с динамическими фильтрами):**
```sql
SELECT id, project_id, name, phone, custom_fields, utm_source, utm_medium, utm_campaign, utm_term, utm_content, ip_address, user_agent, created_at
FROM leads
WHERE ($1::uuid IS NULL OR project_id = $1)
  AND ($2::timestamptz IS NULL OR created_at >= $2)
  AND ($3::timestamptz IS NULL OR created_at <= $3)
ORDER BY created_at DESC
LIMIT $4 OFFSET $5;
```

**Count:**
```sql
SELECT COUNT(*) FROM leads
WHERE ($1::uuid IS NULL OR project_id = $1)
  AND ($2::timestamptz IS NULL OR created_at >= $2)
  AND ($3::timestamptz IS NULL OR created_at <= $3);
```

**Delete:**
```sql
DELETE FROM leads WHERE id = $1;
```

**ListForExport (без LIMIT — весь объём для CSV):**
```sql
SELECT l.id, p.name as project_name, l.name, l.phone, l.custom_fields, l.utm_source, l.utm_medium, l.utm_campaign, l.utm_term, l.utm_content, l.ip_address, l.user_agent, l.created_at
FROM leads l
JOIN projects p ON l.project_id = p.id
WHERE ($1::uuid IS NULL OR l.project_id = $1)
  AND ($2::timestamptz IS NULL OR l.created_at >= $2)
  AND ($3::timestamptz IS NULL OR l.created_at <= $3)
ORDER BY l.created_at DESC;
```

---

## 7. Service layer

Файл: `internal/service/lead_service.go`

### 7.1 Интерфейс

```go
type LeadService struct {
    leadRepo    repository.LeadRepository
    projectRepo repository.ProjectRepository
}

func (s *LeadService) Submit(ctx context.Context, req domain.PublicLeadRequest, ip string, userAgent string) (*domain.Lead, error)
func (s *LeadService) List(ctx context.Context, params repository.LeadListParams) ([]*domain.Lead, int, error)
func (s *LeadService) Get(ctx context.Context, id uuid.UUID) (*domain.Lead, error)
func (s *LeadService) Delete(ctx context.Context, id uuid.UUID) error
func (s *LeadService) Count(ctx context.Context, params repository.LeadCountParams) (int, error)
func (s *LeadService) ExportCSV(ctx context.Context, w io.Writer, params repository.LeadExportParams) error
```

### 7.2 Логика Submit

1. **Валидация**: проверка обязательных полей (`project`, `name`, `phone`)
2. **Валидация длин**: name ≤ 255, phone ≤ 50, custom_fields ≤ 10 KB
3. **Резолвинг проекта**: поиск проекта по slug через `projectRepo.GetByName(slug)` → получение `project_id`
4. **Заполнение полей**: IP, User-Agent, created_at
5. **Сохранение**: `leadRepo.Create(lead)`
6. **Возврат**: созданная заявка с ID и created_at

### 7.3 Логика ExportCSV

1. Получение заявок через `leadRepo.ListForExport(params)`
2. Запись BOM (`\xEF\xBB\xBF`) для Excel
3. Запись CSV-заголовков (в кодировке UTF-8)
4. Итерация по заявкам, запись строк
5. `custom_fields` сериализуется как JSON-строка в одну колонку

---

## 8. Handlers

### 8.1 PublicLeadHandler

Файл: `internal/api/handlers/public_leads.go`

```go
type PublicLeadHandler struct {
    leadService *service.LeadService
}

// POST /api/v1/public/leads
func (h *PublicLeadHandler) Submit(w http.ResponseWriter, r *http.Request)
```

**Логика Submit handler:**
1. Decode JSON body → `PublicLeadRequest`
2. Извлечь IP из `r.Header.Get("X-Forwarded-For")` → `r.Header.Get("X-Real-IP")` → `r.RemoteAddr`
3. Извлечь User-Agent из `r.Header.Get("User-Agent")`
4. Вызов `leadService.Submit(ctx, req, ip, userAgent)`
5. Ответ 201 с `{ "data": { "id": "...", "status": "created" } }`

### 8.2 LeadHandler (admin)

Файл: `internal/api/handlers/leads.go`

```go
type LeadHandler struct {
    leadService *service.LeadService
}

// GET /api/v1/leads
func (h *LeadHandler) List(w http.ResponseWriter, r *http.Request)

// GET /api/v1/leads/{id}
func (h *LeadHandler) Get(w http.ResponseWriter, r *http.Request)

// DELETE /api/v1/leads/{id}
func (h *LeadHandler) Delete(w http.ResponseWriter, r *http.Request)

// GET /api/v1/leads/count
func (h *LeadHandler) Count(w http.ResponseWriter, r *http.Request)

// GET /api/v1/leads/export
func (h *LeadHandler) Export(w http.ResponseWriter, r *http.Request)
```

---

## 9. CORS middleware

Файл: `internal/api/middleware/cors.go`

### 9.1 Спецификация

CORS-middleware применяется ТОЛЬКО к маршрутам `/api/v1/public/*`. Административные маршруты не получают CORS-заголовков.

```go
func PublicCORS(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
        w.Header().Set("Access-Control-Max-Age", "86400")

        if r.Method == http.MethodOptions {
            w.WriteHeader(http.StatusNoContent)
            return
        }

        next.ServeHTTP(w, r)
    })
}
```

### 9.2 Заголовки

| Заголовок | Значение | Описание |
|-----------|----------|----------|
| Access-Control-Allow-Origin | `*` | Разрешить все origins |
| Access-Control-Allow-Methods | `POST, OPTIONS` | Только POST (отправка заявки) и OPTIONS (preflight) |
| Access-Control-Allow-Headers | `Content-Type` | Разрешить Content-Type header |
| Access-Control-Max-Age | `86400` | Кэширование preflight на 24 часа |

---

## 10. Изменения в роутере

Файл: `internal/api/router.go`

```go
// Публичные маршруты (без auth, с CORS, с rate limiting)
r.Route("/api/v1/public", func(r chi.Router) {
    r.Use(middleware.PublicCORS)
    r.Use(middleware.PublicRateLimit(5))  // 5 req/sec per IP
    r.Post("/leads", publicLeadHandler.Submit)
})

// Административные маршруты (с auth)
r.Route("/api/v1", func(r chi.Router) {
    r.Use(authMiddleware)

    // ... существующие маршруты ...

    // Заявки
    r.Route("/leads", func(r chi.Router) {
        r.Get("/", leadHandler.List)
        r.Get("/count", leadHandler.Count)
        r.Get("/export", leadHandler.Export)
        r.Get("/{id}", leadHandler.Get)
        r.Delete("/{id}", leadHandler.Delete)
    })
})

// Статические файлы (JS SDK)
r.Get("/js/leads.js", serveLeadsSDK)
```

**Важно**: маршруты `/count` и `/export` объявляются ДО `/{id}`, чтобы chi не перехватывал их как UUID.

---

## 11. Web UI компоненты

### 11.1 Страница списка заявок (LeadsList)

Файл: `web/src/pages/LeadsList.tsx`

**Функциональность:**
- Таблица заявок с колонками: Дата, Проект, Имя, Телефон, UTM Source
- Фильтры: выпадающий список проектов, датапикер (date_from / date_to)
- Пагинация (кнопки страниц, показатель "Показано X из Y")
- Кнопка "Скачать CSV" (с учётом текущих фильтров)
- Клик по строке — раскрытие детализации (кастомные поля, UTM, IP, User-Agent)
- Кнопка удаления заявки (с подтверждением)

### 11.2 Встраивание в навигацию

- Добавить пункт "Заявки" в sidebar-навигацию (`web/src/components/Layout.tsx`)
- Маршрут: `/leads`

### 11.3 Вкладка Leads на странице проекта

Файл: `web/src/pages/ProjectDetail.tsx` (добавление вкладки)

**Функциональность:**
- Вкладка "Заявки" на странице проекта
- Отображает LeadsList с предустановленным фильтром по текущему проекту
- Счётчик заявок на вкладке (badge)

### 11.4 Компонент детализации заявки (LeadDetail)

Файл: `web/src/components/LeadDetail.tsx`

**Функциональность:**
- Раскрывающийся блок внутри таблицы (expand row)
- Полные данные заявки: все поля, кастомные поля в виде таблицы key-value
- UTM-метки, IP, User-Agent
- Кнопка удаления

---

## 12. Безопасность

### 12.1 Rate limiting публичного endpoint

| Параметр | Значение |
|----------|----------|
| Лимит | 5 запросов в секунду на IP |
| Алгоритм | Token bucket (пакет `golang.org/x/time/rate`) |
| Хранение | In-memory map с TTL (очистка записей старше 10 минут) |
| Ответ при превышении | HTTP 429 + заголовок `Retry-After` |

Реализация: отдельный rate limiter для публичных маршрутов (не смешивается с общим rate limiter платформы).

### 12.2 Валидация входных данных

| Поле | Ограничение |
|------|------------|
| project (slug) | Обязательное, 1-100 символов, `^[a-z0-9][a-z0-9-]*[a-z0-9]$` |
| name | Обязательное, 1-255 символов |
| phone | Обязательное, 1-50 символов |
| custom_fields | JSON-объект, максимум 10 KB |
| utm_* | Опциональные, 0-255 символов каждое |

### 12.3 CORS

- Публичный endpoint `/api/v1/public/leads` — `Access-Control-Allow-Origin: *`
- Административные endpoints — без CORS (доступ только через admin-панель на том же домене)

### 12.4 IP tracking

Порядок определения IP клиента:
1. `X-Forwarded-For` (первый IP из списка) — Traefik проставляет
2. `X-Real-IP` — fallback
3. `r.RemoteAddr` — последний fallback

---

## 13. Декомпозиция задач

> Статусы: `pending` | `in_progress` | `done` | `blocked`

### Фаза L1: Бэкенд — ядро

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| L1.1 | Миграция goose: таблица `leads` + индексы | Фаза 1B (основные миграции) | `pending` |
| L1.2 | Domain-сущность `Lead` (`internal/domain/lead.go`): struct + DTO `PublicLeadRequest` | — | `pending` |
| L1.3 | Repository: `LeadRepository` (`internal/repository/lead_repo.go`): Create, GetByID, ListByProject, Delete, CountByProject, ListForExport | L1.1, L1.2 | `pending` |
| L1.4 | Service: `LeadService` (`internal/service/lead_service.go`): Submit (валидация + резолвинг slug → project_id), List, Get, Delete, Count, ExportCSV | L1.3 | `pending` |
| L1.5 | Тесты: repository (unit) + service (unit) | L1.4 | `pending` |

### Фаза L2: Бэкенд — API

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| L2.1 | CORS middleware (`internal/api/middleware/cors.go`): PublicCORS | — | `pending` |
| L2.2 | Rate limiting для публичных маршрутов: 5 req/sec per IP, отдельный limiter | — | `pending` |
| L2.3 | Handler: `PublicLeadHandler` (`internal/api/handlers/public_leads.go`): Submit + IP/UA extraction | L1.4, L2.1, L2.2 | `pending` |
| L2.4 | Handler: `LeadHandler` (`internal/api/handlers/leads.go`): List, Get, Delete, Count, Export | L1.4 | `pending` |
| L2.5 | Обновление роутера (`internal/api/router.go`): публичные + admin маршруты для leads | L2.3, L2.4 | `pending` |
| L2.6 | Тесты: API endpoints (integration) | L2.5 | `pending` |

### Фаза L3: JS SDK

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| L3.1 | JS SDK (`web/public/js/leads.js`): auto form intercept, UTM parsing, POST request, success/error handling | L2.5 | `pending` |
| L3.2 | Отдача `leads.js` как статического файла через Go (embed или file server) | L3.1 | `pending` |
| L3.3 | Тесты: ручное тестирование SDK с тестовой формой | L3.2 | `pending` |

### Фаза L4: Web UI

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| L4.1 | Компонент `LeadDetail` (`web/src/components/LeadDetail.tsx`): раскрывающиеся детали заявки | L2.5 | `pending` |
| L4.2 | Страница `LeadsList` (`web/src/pages/LeadsList.tsx`): таблица, фильтры (проект, даты), пагинация, CSV-кнопка | L4.1 | `pending` |
| L4.3 | Добавление пункта "Заявки" в sidebar навигацию + маршрут `/leads` | L4.2 | `pending` |
| L4.4 | Вкладка "Заявки" на странице проекта (`ProjectDetail.tsx`): LeadsList с фильтром по проекту + badge-счётчик | L4.2 | `pending` |
| L4.5 | Пересборка и тестирование embed.FS с новыми компонентами | L4.4 | `pending` |

### Граф зависимостей

```
L1.1 (миграция) ──┐
L1.2 (domain)  ───┤
                   ▼
              L1.3 (repository)
                   │
                   ▼
              L1.4 (service)
                   │
            ┌──────┼──────┐
            ▼      ▼      ▼
     L2.1 (CORS) L2.2  L1.5 (тесты)
            │    (rate)
            ▼      │
     L2.3 (public handler) ◄─┘
            │
            ├──► L2.4 (admin handler)
            │         │
            ▼         ▼
       L2.5 (router) ◄─┘
            │
     ┌──────┼──────┐
     ▼      ▼      ▼
  L3.1   L4.1    L2.6
  (SDK)  (detail) (тесты)
     │      │
     ▼      ▼
  L3.2   L4.2 (list)
     │      │
     ▼      ▼
  L3.3   L4.3 (nav)
            │
            ▼
         L4.4 (project tab)
            │
            ▼
         L4.5 (embed)
```

**Критический путь**: L1.1 → L1.3 → L1.4 → L2.3 → L2.5 → L4.2 → L4.4 → L4.5

**Параллельные ветки**:
- L1.2 (domain) — можно начать сразу
- L2.1 (CORS) и L2.2 (rate limit) — можно параллелить с L1.x
- L3.x (JS SDK) и L4.x (Web UI) — можно параллелить после L2.5

---

## 14. Маппинг требований

Трассировка: каждое функциональное требование из бизнес-документа покрыто конкретным техническим решением.

| BR ID | Бизнес-требование | Техническое решение |
|-------|-------------------|---------------------|
| FR-L1.1 | Публичный API для приёма заявок | POST /api/v1/public/leads, PublicLeadHandler (раздел 4.1, 8.1) |
| FR-L1.2 | Привязка заявки к проекту по slug | LeadService.Submit: резолвинг slug → project_id (раздел 7.2) |
| FR-L1.3 | Обязательные поля: project, name, phone | Валидация в LeadService.Submit (раздел 7.2, 12.2) |
| FR-L1.4 | Кастомные поля (JSONB) | Колонка `custom_fields JSONB` в таблице leads (раздел 2.1) |
| FR-L1.5 | Автосбор UTM-меток | Отдельные колонки utm_* в БД, парсинг в JS SDK (раздел 2.1, 5.2) |
| FR-L1.6 | Автоопределение IP | Извлечение из X-Forwarded-For/X-Real-IP в handler (раздел 8.1, 12.4) |
| FR-L1.7 | Автоопределение User-Agent | Извлечение из заголовка User-Agent в handler (раздел 8.1) |
| FR-L1.8 | CORS для всех origins | PublicCORS middleware, Allow-Origin: * (раздел 9) |
| FR-L1.9 | Rate limiting 5 req/sec per IP | Отдельный PublicRateLimit middleware (раздел 10, 12.1) |
| FR-L2.1 | Список заявок с пагинацией | GET /api/v1/leads с page/per_page (раздел 4.2) |
| FR-L2.2 | Фильтрация по проекту | Query parameter project_id (раздел 4.2, 6.2) |
| FR-L2.3 | Фильтрация по датам | Query parameters date_from/date_to (раздел 4.2, 6.2) |
| FR-L2.4 | Детализация заявки | GET /api/v1/leads/{id}, LeadDetail компонент (раздел 4.2, 11.4) |
| FR-L2.5 | Счётчик заявок | GET /api/v1/leads/count (раздел 4.2) |
| FR-L3.1 | Удаление заявки | DELETE /api/v1/leads/{id} (раздел 4.2) |
| FR-L3.2 | CSV-экспорт | GET /api/v1/leads/export с Content-Type: text/csv (раздел 4.2, 7.3) |
| FR-L4.1 | Встраиваемый JS-скрипт | leads.js, подключение через <script> тег (раздел 5.1) |
| FR-L4.2 | Атрибут data-project | Парсинг в JS SDK при инициализации (раздел 5.2) |
| FR-L4.3 | Автоперехват форм | querySelectorAll('[data-form="lead"]'), submit listener (раздел 5.2) |
| FR-L4.4 | Парсинг UTM из URL | URLSearchParams в JS SDK (раздел 5.2) |
| FR-L4.5 | Callback success/error | window.NJILeads.onSuccess/onError (раздел 5.2) |
| FR-L4.6 | Визуальная обратная связь | CSS-классы nji-lead-success/nji-lead-error (раздел 5.2) |
| FR-L5.1 | Уведомления (Post-MVP) | Интеграция с существующим Notifier (раздел 9.4 основного ТЗ) |

---

## 15. Ограничения и допущения

1. **Без статусов**: заявки не имеют статуса (новая/обработана/закрыта) — это MVP
2. **Без дедупликации**: одинаковые заявки (тот же телефон) не объединяются
3. **Без CRM**: экспорт только в CSV, интеграции с внешними CRM — вне scope
4. **Без автоочистки**: заявки старше 1 года не удаляются автоматически (Post-MVP)
5. **Один лимит**: rate limit 5 req/sec per IP фиксирован, не настраивается через конфиг
6. **Без поиска по custom_fields**: JSONB-колонка не индексируется, полнотекстовый поиск не поддерживается
