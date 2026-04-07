# Модуль «Аналитика» (Analytics) — Техническое задание

> Версия: 1.0 | Дата: 2026-03-23
> На основе: [ANALYTICS_BUSINESS_REQUIREMENTS.md](./ANALYTICS_BUSINESS_REQUIREMENTS.md)
> Платформа: [TECHNICAL_SPEC.md](./TECHNICAL_SPEC.md)

---

## 1. Обзор модуля

### 1.1 Назначение

Модуль Analytics расширяет платформу `next_js_infra` функциональностью сбора и анализа поведения пользователей на лендингах. События поступают через публичный API (без аутентификации, с CORS и rate limiting), буферизируются в памяти, записываются пакетами в PostgreSQL, агрегируются ежедневно и отображаются в admin-панели с возможностью AI-экспорта.

### 1.2 Границы модуля

Модуль добавляет:
- Таблицы `analytics_sessions`, `analytics_events` (партиционированная), `analytics_aggregates` в схему `platform`
- Публичные API-endpoints (без auth): приём батча событий, heartbeat сессии
- Административные API-endpoints (с auth): дашборд, сессии, секции, экспорт, запуск агрегации
- JS SDK (`analytics.js`) — статический файл, отдаваемый платформой
- In-memory event buffer с фоновым flush
- Cron-задачу ежедневной агрегации
- Компоненты Web UI для дашборда, сессий, секций и AI-экспорта

Модуль НЕ затрагивает:
- Пайплайн деплоя
- Docker-интеграцию
- Существующие API-endpoints
- Модуль Leads

---

## 2. Архитектура

### 2.1 Три уровня данных

```
┌─────────────┐     ┌──────────────┐     ┌───────────────────┐
│   Events    │ ──► │   Sessions   │ ──► │    Aggregates     │
│ (сырые)     │     │ (группировка)│     │ (ежедневные)      │
│ 90 дней     │     │ 90 дней      │     │ бессрочно         │
│ партиции    │     │              │     │                   │
└─────────────┘     └──────────────┘     └───────────────────┘
```

**Events** — отдельные действия пользователя (клик, скролл, просмотр секции). Партиционируются по месяцам, хранятся 90 дней.

**Sessions** — группировка событий по визиту. Содержат агрегированную информацию: длительность, максимальный скролл, bounce, conversion.

**Aggregates** — ежедневные итоги по проекту. Используются для быстрого отображения дашборда без сканирования сырых данных.

### 2.2 Поток данных

```
  Browser (JS SDK)
       │
       │  POST /api/v1/public/analytics/events  (batch, каждые 5с)
       │  POST /api/v1/public/analytics/session  (heartbeat, каждые 30с)
       ▼
  ┌─────────────┐
  │  Handler    │ ── HTTP 202 Accepted (мгновенный ответ)
  └──────┬──────┘
         │
         ▼
  ┌─────────────┐
  │ Event Buffer│ ── in-memory, swap pattern
  │ (Go chan)   │
  └──────┬──────┘
         │  background goroutine (каждые 2с или 500 событий)
         ▼
  ┌─────────────┐
  │ Repository  │ ── pgx.CopyFrom (COPY protocol)
  │ (Batch)     │
  └──────┬──────┘
         │
         ▼
  ┌─────────────┐
  │ PostgreSQL  │
  │ (partitioned│
  │  tables)    │
  └─────────────┘
         │
         │  Cron (ежедневно, 03:00 UTC)
         ▼
  ┌─────────────┐
  │ Aggregator  │ ── SELECT + INSERT INTO analytics_aggregates
  └─────────────┘
```

---

## 3. Схема базы данных

### 3.1 Таблица `analytics_sessions`

```sql
CREATE TABLE analytics_sessions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    session_id      VARCHAR(36) NOT NULL,       -- уникальный ID сессии (генерируется в JS SDK)
    visitor_id      VARCHAR(36) NOT NULL,        -- persistent ID посетителя (localStorage)
    page_url        TEXT NOT NULL DEFAULT '',
    page_title      VARCHAR(500) DEFAULT '',
    referrer        TEXT DEFAULT '',
    utm_source      VARCHAR(255) DEFAULT '',
    utm_medium      VARCHAR(255) DEFAULT '',
    utm_campaign    VARCHAR(255) DEFAULT '',
    utm_term        VARCHAR(255) DEFAULT '',
    utm_content     VARCHAR(255) DEFAULT '',
    device_type     VARCHAR(20) DEFAULT '',      -- desktop | mobile | tablet
    screen_width    INT DEFAULT 0,
    screen_height   INT DEFAULT 0,
    browser         VARCHAR(100) DEFAULT '',
    os              VARCHAR(100) DEFAULT '',
    ip_address      VARCHAR(45) DEFAULT '',
    user_agent      TEXT DEFAULT '',
    started_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    ended_at        TIMESTAMPTZ,
    duration_seconds INT DEFAULT 0,
    max_scroll_depth INT DEFAULT 0,              -- 0-100 (процент)
    is_bounce       BOOLEAN DEFAULT TRUE,
    has_conversion  BOOLEAN DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_asessions_session_id ON analytics_sessions(session_id);
CREATE INDEX idx_asessions_project ON analytics_sessions(project_id, started_at DESC);
```

### 3.2 Таблица `analytics_events` (партиционированная)

```sql
CREATE TABLE analytics_events (
    id              BIGSERIAL,
    project_id      UUID NOT NULL,
    session_id      VARCHAR(36) NOT NULL,
    event_type      VARCHAR(50) NOT NULL,        -- pageview, scroll, click, hover, form_focus, form_submit, copy, section_view, rage_click, engagement_time
    timestamp       TIMESTAMPTZ NOT NULL DEFAULT now(),
    element_selector TEXT DEFAULT '',             -- CSS-селектор (уникальный путь)
    element_tag     VARCHAR(20) DEFAULT '',       -- button, a, input, div и т.д.
    element_id      VARCHAR(255) DEFAULT '',      -- HTML id атрибут
    element_classes VARCHAR(500) DEFAULT '',      -- CSS-классы через пробел
    element_text    VARCHAR(500) DEFAULT '',      -- текстовое содержимое (обрезанное)
    section_name    VARCHAR(255) DEFAULT '',      -- ближайшая секция
    event_data      JSONB DEFAULT '{}',           -- доп. данные: scroll_depth, hover_duration и т.д.
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at);

-- Начальные партиции
CREATE TABLE analytics_events_2026_03 PARTITION OF analytics_events
    FOR VALUES FROM ('2026-03-01') TO ('2026-04-01');
CREATE TABLE analytics_events_2026_04 PARTITION OF analytics_events
    FOR VALUES FROM ('2026-04-01') TO ('2026-05-01');
CREATE TABLE analytics_events_2026_05 PARTITION OF analytics_events
    FOR VALUES FROM ('2026-05-01') TO ('2026-06-01');

CREATE INDEX idx_aevents_session ON analytics_events(session_id, timestamp);
CREATE INDEX idx_aevents_project_type ON analytics_events(project_id, event_type, timestamp);
```

### 3.3 Таблица `analytics_aggregates`

```sql
CREATE TABLE analytics_aggregates (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id          UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    date                DATE NOT NULL,
    total_sessions      INT DEFAULT 0,
    total_pageviews     INT DEFAULT 0,
    avg_duration_seconds FLOAT DEFAULT 0,
    avg_scroll_depth    FLOAT DEFAULT 0,
    bounce_rate         FLOAT DEFAULT 0,          -- 0.0-1.0
    conversion_rate     FLOAT DEFAULT 0,          -- 0.0-1.0
    top_sections        JSONB DEFAULT '[]',       -- [{name, views, avg_time}]
    top_clicked_elements JSONB DEFAULT '[]',      -- [{selector, text, count}]
    rage_click_elements JSONB DEFAULT '[]',       -- [{selector, text, count}]
    drop_off_sections   JSONB DEFAULT '[]',       -- [{section, view_rate}]
    device_breakdown    JSONB DEFAULT '{}',       -- {desktop: N, mobile: N, tablet: N}
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(project_id, date)
);
```

### 3.4 Миграция

Файл: `internal/repository/migrations/008_create_analytics.sql`

Содержит полный DDL всех трёх таблиц с партициями и индексами (см. файл миграции).

### 3.5 Жизненный цикл данных

- При удалении проекта — каскадное удаление `analytics_sessions` и `analytics_aggregates` (`ON DELETE CASCADE`). События в `analytics_events` не имеют FK (для производительности COPY), очищаются cron-задачей.
- Сырые события: retention 90 дней. Партиции старше 90 дней удаляются (`DROP TABLE analytics_events_YYYY_MM`).
- Агрегаты: хранятся бессрочно.
- Новые партиции создаются автоматически cron-задачей за месяц до начала.

---

## 4. Domain-модели

Файл: `internal/domain/analytics.go`

### 4.1 Константы типов событий

```go
const (
    EventTypePageview       = "pageview"
    EventTypeScroll         = "scroll"
    EventTypeClick          = "click"
    EventTypeHover          = "hover"
    EventTypeFormSubmit     = "form_submit"
    EventTypeFormFocus      = "form_focus"
    EventTypeCopy           = "copy"
    EventTypeSectionView    = "section_view"
    EventTypeRageClick      = "rage_click"
    EventTypeEngagementTime = "engagement_time"
)
```

### 4.2 AnalyticsSession

```go
type AnalyticsSession struct {
    ID              string    `json:"id"`
    ProjectID       string    `json:"project_id"`
    SessionID       string    `json:"session_id"`
    VisitorID       string    `json:"visitor_id"`
    PageURL         string    `json:"page_url"`
    PageTitle       string    `json:"page_title,omitempty"`
    Referrer        string    `json:"referrer,omitempty"`
    UTMSource       string    `json:"utm_source,omitempty"`
    UTMMedium       string    `json:"utm_medium,omitempty"`
    UTMCampaign     string    `json:"utm_campaign,omitempty"`
    UTMTerm         string    `json:"utm_term,omitempty"`
    UTMContent      string    `json:"utm_content,omitempty"`
    DeviceType      string    `json:"device_type,omitempty"`
    ScreenWidth     int       `json:"screen_width,omitempty"`
    ScreenHeight    int       `json:"screen_height,omitempty"`
    Browser         string    `json:"browser,omitempty"`
    OS              string    `json:"os,omitempty"`
    IPAddress       string    `json:"-"`
    UserAgent       string    `json:"-"`
    StartedAt       time.Time `json:"started_at"`
    EndedAt         *time.Time `json:"ended_at,omitempty"`
    DurationSeconds int       `json:"duration_seconds"`
    MaxScrollDepth  int       `json:"max_scroll_depth"`
    IsBounce        bool      `json:"is_bounce"`
    HasConversion   bool      `json:"has_conversion"`
    CreatedAt       time.Time `json:"created_at"`
}
```

### 4.3 AnalyticsEvent

```go
type AnalyticsEvent struct {
    ID              int64           `json:"id"`
    ProjectID       string          `json:"project_id"`
    SessionID       string          `json:"session_id"`
    EventType       string          `json:"event_type"`
    Timestamp       time.Time       `json:"timestamp"`
    ElementSelector string          `json:"element_selector,omitempty"`
    ElementTag      string          `json:"element_tag,omitempty"`
    ElementID       string          `json:"element_id,omitempty"`
    ElementClasses  string          `json:"element_classes,omitempty"`
    ElementText     string          `json:"element_text,omitempty"`
    SectionName     string          `json:"section_name,omitempty"`
    EventData       json.RawMessage `json:"event_data,omitempty"`
    CreatedAt       time.Time       `json:"created_at"`
}
```

### 4.4 SessionAggregate (ежедневная агрегация)

```go
type SessionAggregate struct {
    ID                 string          `json:"id"`
    ProjectID          string          `json:"project_id"`
    Date               time.Time       `json:"date"`
    TotalSessions      int             `json:"total_sessions"`
    TotalPageviews     int             `json:"total_pageviews"`
    AvgDurationSeconds float64         `json:"avg_duration_seconds"`
    AvgScrollDepth     float64         `json:"avg_scroll_depth"`
    BounceRate         float64         `json:"bounce_rate"`
    ConversionRate     float64         `json:"conversion_rate"`
    TopSections        json.RawMessage `json:"top_sections"`
    TopClickedElements json.RawMessage `json:"top_clicked_elements"`
    RageClickElements  json.RawMessage `json:"rage_click_elements"`
    DropOffSections    json.RawMessage `json:"drop_off_sections"`
    DeviceBreakdown    json.RawMessage `json:"device_breakdown"`
    CreatedAt          time.Time       `json:"created_at"`
}
```

### 4.5 Response-модели

```go
// AnalyticsOverview — ответ для дашборда (агрегация за период)
type AnalyticsOverview struct {
    TotalSessions      int     `json:"total_sessions"`
    TotalPageviews     int     `json:"total_pageviews"`
    AvgDurationSeconds float64 `json:"avg_duration_seconds"`
    AvgScrollDepth     float64 `json:"avg_scroll_depth"`
    BounceRate         float64 `json:"bounce_rate"`
    ConversionRate     float64 `json:"conversion_rate"`
}

// SectionAnalytics — аналитика по секции
type SectionAnalytics struct {
    Name           string           `json:"name"`
    ViewRate       float64          `json:"view_rate"`
    AvgViewDuration float64         `json:"avg_view_duration"`
    ClickRate      float64          `json:"click_rate"`
    TopClicks      []ClickedElement `json:"top_clicks"`
}

// ClickedElement — кликнутый элемент
type ClickedElement struct {
    Selector string `json:"selector"`
    Text     string `json:"text"`
    Count    int    `json:"count"`
}

// FrictionPoint — точка «трения» (проблемный элемент)
type FrictionPoint struct {
    Type     string `json:"type"`      // rage_click, drop_off, low_engagement
    Selector string `json:"selector"`
    Text     string `json:"text"`
    Count    int    `json:"count"`
}

// FunnelStep — шаг воронки секций
type FunnelStep struct {
    Section  string  `json:"section"`
    ViewRate float64 `json:"view_rate"`
}

// AnalyticsExport — полный экспорт для AI-анализа
type AnalyticsExport struct {
    Project         string             `json:"project"`
    Period          ExportPeriod       `json:"period"`
    Summary         AnalyticsOverview  `json:"summary"`
    Funnel          []FunnelStep       `json:"funnel"`
    Sections        []SectionAnalytics `json:"sections"`
    FrictionPoints  []FrictionPoint    `json:"friction_points"`
    DeviceBreakdown map[string]int     `json:"device_breakdown"`
}

type ExportPeriod struct {
    From string `json:"from"`
    To   string `json:"to"`
}
```

---

## 5. API endpoints

### 5.1 Публичные endpoints (без аутентификации)

| Метод | Путь | Описание | Auth | CORS | Rate Limit |
|-------|------|----------|------|------|------------|
| POST | /api/v1/public/analytics/events | Приём батча событий | — | Allow all origins | 30 req/sec per IP |
| POST | /api/v1/public/analytics/session | Heartbeat сессии (обновление длительности, скролла) | — | Allow all origins | 30 req/sec per IP |
| OPTIONS | /api/v1/public/analytics/* | CORS preflight | — | Allow all origins | — |

#### POST /api/v1/public/analytics/events

**Request Body:**
```json
{
  "project": "my-landing",
  "session_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "visitor_id": "v1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "events": [
    {
      "type": "click",
      "timestamp": "2026-03-23T12:00:01.234Z",
      "element": {
        "selector": "section.hero > div > button.cta",
        "tag": "button",
        "id": "submit-btn",
        "classes": "cta primary",
        "text": "Оставить заявку"
      },
      "section": "hero",
      "data": {}
    },
    {
      "type": "scroll",
      "timestamp": "2026-03-23T12:00:05.000Z",
      "element": {},
      "section": "",
      "data": { "depth": 50 }
    }
  ]
}
```

**Response 202:**
```json
{
  "data": {
    "accepted": 2
  }
}
```

**Ошибки:**
- `400` — невалидный JSON или отсутствуют обязательные поля
- `422` — слишком большой батч (>50 событий) или невалидные типы событий
- `429` — превышен rate limit

#### POST /api/v1/public/analytics/session

**Request Body:**
```json
{
  "project": "my-landing",
  "session_id": "a1b2c3d4-...",
  "visitor_id": "v1b2c3d4-...",
  "page_url": "https://my-landing.example.com/",
  "page_title": "Мой лендинг",
  "referrer": "https://google.com",
  "utm_source": "google",
  "utm_medium": "cpc",
  "utm_campaign": "spring",
  "device_type": "desktop",
  "screen_width": 1920,
  "screen_height": 1080,
  "browser": "Chrome 120",
  "os": "Windows 11",
  "duration_seconds": 45,
  "max_scroll_depth": 75,
  "is_bounce": false,
  "has_conversion": false
}
```

**Response 200:**
```json
{
  "data": {
    "status": "ok"
  }
}
```

### 5.2 Административные endpoints (требуется аутентификация)

| Метод | Путь | Описание | Auth |
|-------|------|----------|------|
| GET | /api/v1/analytics/overview | Дашборд: ключевые метрики за период | Any |
| GET | /api/v1/analytics/sessions | Список сессий с пагинацией | Any |
| GET | /api/v1/analytics/sessions/{session_id} | Детализация сессии (timeline событий) | Any |
| GET | /api/v1/analytics/sections | Аналитика секций (воронка, engagement) | Any |
| GET | /api/v1/analytics/export | AI-экспорт (JSON) | Any |
| POST | /api/v1/analytics/aggregate | Ручной запуск агрегации за дату | Any |

#### GET /api/v1/analytics/overview

**Query Parameters:**
| Параметр | Тип | Описание | По умолчанию |
|----------|-----|----------|-------------|
| project_id | UUID | Фильтр по проекту | — (все проекты) |
| date_from | ISO 8601 | Начало периода | 30 дней назад |
| date_to | ISO 8601 | Конец периода | сегодня |

**Response 200:**
```json
{
  "data": {
    "total_sessions": 1250,
    "total_pageviews": 1580,
    "avg_duration_seconds": 45.3,
    "avg_scroll_depth": 62.5,
    "bounce_rate": 0.35,
    "conversion_rate": 0.08
  }
}
```

#### GET /api/v1/analytics/sessions

**Query Parameters:**
| Параметр | Тип | Описание | По умолчанию |
|----------|-----|----------|-------------|
| project_id | UUID | Фильтр по проекту | — |
| date_from | ISO 8601 | Начало периода | — |
| date_to | ISO 8601 | Конец периода | — |
| page | int | Номер страницы | 1 |
| per_page | int | Записей на странице (max 100) | 20 |

**Response 200:**
```json
{
  "data": [
    {
      "id": "...",
      "session_id": "a1b2c3d4-...",
      "visitor_id": "v1b2c3d4-...",
      "page_url": "https://my-landing.example.com/",
      "device_type": "desktop",
      "started_at": "2026-03-23T12:00:00Z",
      "duration_seconds": 45,
      "max_scroll_depth": 75,
      "is_bounce": false,
      "has_conversion": true,
      "event_count": 23
    }
  ],
  "meta": {
    "total": 1250,
    "page": 1,
    "per_page": 20
  }
}
```

#### GET /api/v1/analytics/sessions/{session_id}

**Response 200:**
```json
{
  "data": {
    "session": {
      "id": "...",
      "session_id": "a1b2c3d4-...",
      "visitor_id": "v1b2c3d4-...",
      "page_url": "https://my-landing.example.com/",
      "page_title": "Мой лендинг",
      "referrer": "https://google.com",
      "utm_source": "google",
      "device_type": "desktop",
      "browser": "Chrome 120",
      "os": "Windows 11",
      "started_at": "2026-03-23T12:00:00Z",
      "duration_seconds": 45,
      "max_scroll_depth": 75,
      "is_bounce": false,
      "has_conversion": true
    },
    "events": [
      {
        "event_type": "pageview",
        "timestamp": "2026-03-23T12:00:00Z",
        "element_selector": "",
        "section_name": "",
        "event_data": {}
      },
      {
        "event_type": "section_view",
        "timestamp": "2026-03-23T12:00:02Z",
        "element_selector": "section.hero",
        "section_name": "hero",
        "event_data": { "visible_percent": 100 }
      },
      {
        "event_type": "click",
        "timestamp": "2026-03-23T12:00:05Z",
        "element_selector": "section.hero > button.cta",
        "element_tag": "button",
        "element_text": "Оставить заявку",
        "section_name": "hero",
        "event_data": {}
      }
    ]
  }
}
```

#### GET /api/v1/analytics/sections

**Query Parameters:** `project_id`, `date_from`, `date_to` (аналогично overview)

**Response 200:**
```json
{
  "data": {
    "funnel": [
      { "section": "hero", "view_rate": 1.0 },
      { "section": "features", "view_rate": 0.78 },
      { "section": "pricing", "view_rate": 0.45 },
      { "section": "testimonials", "view_rate": 0.32 },
      { "section": "cta-bottom", "view_rate": 0.28 }
    ],
    "sections": [
      {
        "name": "hero",
        "view_rate": 1.0,
        "avg_view_duration": 8.5,
        "click_rate": 0.12,
        "top_clicks": [
          { "selector": "button.cta", "text": "Оставить заявку", "count": 150 },
          { "selector": "a.learn-more", "text": "Узнать больше", "count": 89 }
        ]
      }
    ]
  }
}
```

#### GET /api/v1/analytics/export

**Query Parameters:** `project_id` (обязательный), `date_from`, `date_to`

**Response 200:**
```json
{
  "data": {
    "export": { "...полный JSON (см. раздел 11)" },
    "prompt_template": "Ты — эксперт по конверсии лендингов. Проанализируй данные аналитики поведения пользователей..."
  }
}
```

#### POST /api/v1/analytics/aggregate

**Request Body:**
```json
{
  "project_id": "e5f6g7h8-...",
  "date": "2026-03-22"
}
```

**Response 200:**
```json
{
  "data": {
    "status": "aggregated",
    "date": "2026-03-22"
  }
}
```

---

## 6. JS SDK спецификация

### 6.1 Подключение

Скрипт отдаётся платформой как статический файл: `GET /js/analytics.js`

```html
<script
  src="https://lp.ag-media.ru/js/analytics.js"
  data-project="my-landing"
  defer
></script>
```

### 6.2 Типы событий

| Тип | Триггер | Данные в `event_data` |
|-----|---------|----------------------|
| `pageview` | DOMContentLoaded | `{}` |
| `scroll` | scroll (throttled 200ms), пороги 25/50/75/100 | `{ "depth": 50 }` |
| `click` | click на любом элементе | `{ "x": 150, "y": 300 }` |
| `hover` | mouseenter + setTimeout 500ms (отменяется при mouseleave) | `{ "duration_ms": 1200 }` |
| `form_focus` | focusin на input/textarea/select | `{ "field_name": "email", "field_type": "email" }` |
| `form_submit` | submit на form | `{ "form_id": "contact-form", "fields_count": 4 }` |
| `copy` | copy event | `{ "text_length": 45 }` |
| `section_view` | IntersectionObserver (threshold 0.5, delay 1s) | `{ "visible_percent": 75, "view_time_ms": 3200 }` |
| `rage_click` | 3+ click по одному элементу за 2с | `{ "click_count": 5 }` |
| `engagement_time` | каждые 30с активного взаимодействия | `{ "total_seconds": 30, "active_seconds": 25 }` |

### 6.3 Идентификация элементов

Для каждого события SDK определяет:

1. **selector** — уникальный CSS-селектор от корня до элемента. Алгоритм: id > nth-child path. Пример: `#main > section:nth-child(2) > div > button.cta`
2. **tag** — HTML-тег (`button`, `a`, `input`, `div`)
3. **id** — значение атрибута `id` (если есть)
4. **classes** — CSS-классы через пробел (если есть)
5. **text** — `element.textContent.trim().substring(0, 500)`
6. **section** — ближайший родитель `<section>`, или элемент с `[data-section]`, значение: `data-section` attribute value или section id/class

### 6.4 Батчинг и отправка

```
┌──────────────┐       ┌─────────────┐       ┌──────────────┐
│ Event occurs │ ───►  │   Buffer    │ ───►  │ POST /events │
│ (click,      │       │ (Array,     │       │ (fetch/      │
│  scroll...)  │       │  max 20)    │       │  sendBeacon) │
└──────────────┘       └─────────────┘       └──────────────┘
                            │
                  Flush triggers:
                  - buffer.length >= 20
                  - setInterval 5000ms
                  - visibilitychange (hidden)
                  - beforeunload
```

**Правила отправки:**
- Обычный flush: `fetch()` с `POST`
- При закрытии страницы (beforeunload, visibilitychange=hidden): `navigator.sendBeacon()`
- Retry: при ошибке сети — retry через 10с (максимум 2 попытки)

### 6.5 Жизненный цикл сессии

1. **Инициализация**: при загрузке скрипта
   - Читает `visitor_id` из `localStorage` (или генерирует новый UUID)
   - Читает `session_id` из `sessionStorage` (или генерирует новый UUID)
   - Проверяет таймаут: если `last_activity` в localStorage > 30 минут назад — новая сессия
2. **Heartbeat**: каждые 30 секунд отправляет POST на `/api/v1/public/analytics/session` с текущим состоянием (duration, max_scroll, is_bounce, has_conversion)
3. **Завершение**: при visibilitychange (hidden) или beforeunload — финальный heartbeat + flush буфера через sendBeacon

### 6.6 Размер и зависимости

- Vanilla JavaScript, без зависимостей
- Целевой размер: < 10 KB (minified)
- Совместимость: ES2015+ (modern browsers)
- Graceful degradation: если IntersectionObserver не поддерживается — section_view не трекается

---

## 7. Event Buffer (серверная сторона)

### 7.1 Архитектура

```go
type EventBuffer struct {
    mu       sync.Mutex
    events   []domain.AnalyticsEvent
    maxSize  int           // 500
    flushInterval time.Duration  // 2s
    repo     AnalyticsRepository
}
```

### 7.2 Swap pattern

```go
func (b *EventBuffer) Add(events []domain.AnalyticsEvent) {
    b.mu.Lock()
    b.events = append(b.events, events...)
    shouldFlush := len(b.events) >= b.maxSize
    b.mu.Unlock()
    if shouldFlush {
        b.FlushAsync()
    }
}

func (b *EventBuffer) FlushAsync() {
    b.mu.Lock()
    batch := b.events
    b.events = make([]domain.AnalyticsEvent, 0, b.maxSize)
    b.mu.Unlock()

    go func() {
        if err := b.repo.BatchInsertEvents(context.Background(), batch); err != nil {
            log.Error("flush events failed", "error", err, "count", len(batch))
        }
    }()
}
```

### 7.3 Background flush

- Goroutine с тикером каждые 2 секунды вызывает `FlushAsync()`
- При shutdown (graceful) — финальный flush синхронно

---

## 8. Repository layer

Файл: `internal/repository/analytics_repo.go`

### 8.1 Интерфейс

```go
type AnalyticsRepository interface {
    // Events
    BatchInsertEvents(ctx context.Context, events []domain.AnalyticsEvent) error

    // Sessions
    UpsertSession(ctx context.Context, session *domain.AnalyticsSession) error
    GetSessionByID(ctx context.Context, sessionID string) (*domain.AnalyticsSession, error)
    ListSessions(ctx context.Context, params SessionListParams) ([]*domain.AnalyticsSession, int, error)
    GetSessionEvents(ctx context.Context, sessionID string) ([]*domain.AnalyticsEvent, error)

    // Aggregates
    GetOverview(ctx context.Context, params OverviewParams) (*domain.AnalyticsOverview, error)
    GetSectionAnalytics(ctx context.Context, params SectionParams) ([]domain.SectionAnalytics, []domain.FunnelStep, error)
    GetExportData(ctx context.Context, params ExportParams) (*domain.AnalyticsExport, error)

    // Aggregation
    AggregateDay(ctx context.Context, projectID string, date time.Time) error
}

type SessionListParams struct {
    ProjectID *string
    DateFrom  *time.Time
    DateTo    *time.Time
    Page      int
    PerPage   int
}

type OverviewParams struct {
    ProjectID *string
    DateFrom  time.Time
    DateTo    time.Time
}

type SectionParams struct {
    ProjectID *string
    DateFrom  time.Time
    DateTo    time.Time
}

type ExportParams struct {
    ProjectID string
    DateFrom  time.Time
    DateTo    time.Time
}
```

### 8.2 BatchInsertEvents (COPY protocol)

```go
func (r *analyticsRepo) BatchInsertEvents(ctx context.Context, events []domain.AnalyticsEvent) error {
    columns := []string{
        "project_id", "session_id", "event_type", "timestamp",
        "element_selector", "element_tag", "element_id", "element_classes",
        "element_text", "section_name", "event_data", "created_at",
    }

    rows := make([][]interface{}, len(events))
    for i, e := range events {
        rows[i] = []interface{}{
            e.ProjectID, e.SessionID, e.EventType, e.Timestamp,
            e.ElementSelector, e.ElementTag, e.ElementID, e.ElementClasses,
            e.ElementText, e.SectionName, e.EventData, e.CreatedAt,
        }
    }

    _, err := r.pool.CopyFrom(ctx,
        pgx.Identifier{"analytics_events"},
        columns,
        pgx.CopyFromRows(rows),
    )
    return err
}
```

### 8.3 UpsertSession

```sql
INSERT INTO analytics_sessions (
    project_id, session_id, visitor_id, page_url, page_title, referrer,
    utm_source, utm_medium, utm_campaign, utm_term, utm_content,
    device_type, screen_width, screen_height, browser, os,
    ip_address, user_agent, started_at, ended_at,
    duration_seconds, max_scroll_depth, is_bounce, has_conversion
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, now(), $20, $21, $22, $23)
ON CONFLICT (session_id) DO UPDATE SET
    ended_at = now(),
    duration_seconds = EXCLUDED.duration_seconds,
    max_scroll_depth = GREATEST(analytics_sessions.max_scroll_depth, EXCLUDED.max_scroll_depth),
    is_bounce = EXCLUDED.is_bounce,
    has_conversion = analytics_sessions.has_conversion OR EXCLUDED.has_conversion;
```

### 8.4 Aggregation query (AggregateDay)

```sql
INSERT INTO analytics_aggregates (project_id, date, total_sessions, total_pageviews, avg_duration_seconds, avg_scroll_depth, bounce_rate, conversion_rate, top_sections, top_clicked_elements, rage_click_elements, drop_off_sections, device_breakdown)
SELECT
    s.project_id,
    $2::date,
    COUNT(DISTINCT s.session_id),
    COUNT(DISTINCT e.id) FILTER (WHERE e.event_type = 'pageview'),
    AVG(s.duration_seconds),
    AVG(s.max_scroll_depth),
    AVG(CASE WHEN s.is_bounce THEN 1.0 ELSE 0.0 END),
    AVG(CASE WHEN s.has_conversion THEN 1.0 ELSE 0.0 END),
    '[]'::jsonb,  -- заполняется отдельным подзапросом
    '[]'::jsonb,
    '[]'::jsonb,
    '[]'::jsonb,
    jsonb_build_object(
        'desktop', COUNT(*) FILTER (WHERE s.device_type = 'desktop'),
        'mobile', COUNT(*) FILTER (WHERE s.device_type = 'mobile'),
        'tablet', COUNT(*) FILTER (WHERE s.device_type = 'tablet')
    )
FROM analytics_sessions s
LEFT JOIN analytics_events e ON e.session_id = s.session_id
    AND e.created_at >= $2::date AND e.created_at < ($2::date + interval '1 day')
WHERE s.project_id = $1
    AND s.started_at >= $2::date AND s.started_at < ($2::date + interval '1 day')
GROUP BY s.project_id
ON CONFLICT (project_id, date) DO UPDATE SET
    total_sessions = EXCLUDED.total_sessions,
    total_pageviews = EXCLUDED.total_pageviews,
    avg_duration_seconds = EXCLUDED.avg_duration_seconds,
    avg_scroll_depth = EXCLUDED.avg_scroll_depth,
    bounce_rate = EXCLUDED.bounce_rate,
    conversion_rate = EXCLUDED.conversion_rate,
    device_breakdown = EXCLUDED.device_breakdown;
```

---

## 9. Service layer

Файл: `internal/service/analytics_service.go`

### 9.1 Интерфейс

```go
type AnalyticsService struct {
    repo        repository.AnalyticsRepository
    projectRepo repository.ProjectRepository
    buffer      *EventBuffer
}

func (s *AnalyticsService) IngestEvents(ctx context.Context, req PublicEventsRequest, ip string, userAgent string) (int, error)
func (s *AnalyticsService) UpdateSession(ctx context.Context, req PublicSessionRequest, ip string, userAgent string) error
func (s *AnalyticsService) GetOverview(ctx context.Context, params repository.OverviewParams) (*domain.AnalyticsOverview, error)
func (s *AnalyticsService) ListSessions(ctx context.Context, params repository.SessionListParams) ([]*domain.AnalyticsSession, int, error)
func (s *AnalyticsService) GetSessionDetail(ctx context.Context, sessionID string) (*domain.AnalyticsSession, []*domain.AnalyticsEvent, error)
func (s *AnalyticsService) GetSections(ctx context.Context, params repository.SectionParams) ([]domain.SectionAnalytics, []domain.FunnelStep, error)
func (s *AnalyticsService) Export(ctx context.Context, params repository.ExportParams) (*domain.AnalyticsExport, string, error)
func (s *AnalyticsService) AggregateDay(ctx context.Context, projectID string, date time.Time) error
```

### 9.2 Логика IngestEvents

1. **Валидация**: проверка обязательных полей (`project`, `session_id`, `visitor_id`, `events`)
2. **Валидация батча**: максимум 50 событий, валидные event_type
3. **Резолвинг проекта**: поиск проекта по slug → получение `project_id`
4. **Маппинг**: конвертация `PublicEventsRequest` → `[]domain.AnalyticsEvent` с заполнением `project_id`, `created_at`
5. **Буферизация**: `buffer.Add(events)` — мгновенный возврат
6. **Возврат**: количество принятых событий

### 9.3 Логика UpdateSession

1. **Валидация**: проверка обязательных полей
2. **Резолвинг проекта**: slug → project_id
3. **Upsert**: `repo.UpsertSession(session)` — создание или обновление

### 9.4 Логика Export

1. Получение данных через `repo.GetExportData(params)`
2. Формирование шаблона промпта:
   ```
   Ты — эксперт по конверсии лендингов и UX-аналитике.
   Проанализируй данные поведения пользователей на лендинге и дай конкретные рекомендации по улучшению конверсии.

   Обрати внимание на:
   1. Воронку секций — где происходит наибольший drop-off
   2. Фрикционные точки — rage-клики, элементы с низким engagement
   3. Различия в поведении на desktop и mobile
   4. Какие секции привлекают больше всего внимания
   5. Как улучшить path to conversion

   Данные аналитики (JSON):
   ```
3. Возврат `(export, promptTemplate, nil)`

---

## 10. Web UI компоненты

### 10.1 Страница дашборда (AnalyticsDashboard)

Файл: `web/src/pages/AnalyticsDashboard.tsx`

**Функциональность:**
- Карточки метрик: Sessions, Pageviews, Avg Duration, Avg Scroll, Bounce Rate, Conversion Rate
- Фильтры: выпадающий список проектов, датапикер (date_from / date_to)
- Разбивка по устройствам (круговая диаграмма или таблица)
- Маршрут: `/analytics`

### 10.2 Страница сессий (AnalyticsSessions)

Файл: `web/src/pages/AnalyticsSessions.tsx`

**Функциональность:**
- Таблица сессий: visitor_id (обрезанный), дата, длительность, scroll depth, bounce, conversion
- Фильтры: проект, даты
- Пагинация
- Клик по строке → переход к детализации сессии
- Маршрут: `/analytics/sessions`

### 10.3 Детализация сессии (AnalyticsSessionDetail)

Файл: `web/src/pages/AnalyticsSessionDetail.tsx`

**Функциональность:**
- Информация о сессии: устройство, браузер, OS, UTM, referrer
- Timeline событий: вертикальный список с иконками типов событий
- Каждое событие: время, тип, элемент (selector, text), секция, доп. данные
- Маршрут: `/analytics/sessions/{session_id}`

### 10.4 Страница секций (AnalyticsSections)

Файл: `web/src/pages/AnalyticsSections.tsx`

**Функциональность:**
- Воронка секций: горизонтальная диаграмма с процентами
- Таблица секций: name, view_rate, avg_time, click_rate, top clicks
- Фильтры: проект, даты
- Маршрут: `/analytics/sections`

### 10.5 AI-экспорт (AnalyticsExport)

Файл: `web/src/pages/AnalyticsExport.tsx`

**Функциональность:**
- Выбор проекта и периода
- Кнопка «Сгенерировать экспорт»
- Превью JSON (formatted, code block)
- Кнопка «Скопировать JSON» в буфер обмена
- Шаблон промпта (textarea, editable)
- Кнопка «Скопировать промпт + JSON»
- Маршрут: `/analytics/export`

### 10.6 Встраивание в навигацию

- Добавить раздел «Аналитика» в sidebar-навигацию (`web/src/components/Layout.tsx`)
- Подпункты: Dashboard, Sessions, Sections, AI Export
- Вкладка «Аналитика» на странице проекта (`ProjectDetail.tsx`)

---

## 11. AI Export JSON schema

### 11.1 Полный пример

```json
{
  "project": "my-landing",
  "period": {
    "from": "2026-03-01",
    "to": "2026-03-23"
  },
  "summary": {
    "total_sessions": 1250,
    "total_pageviews": 1580,
    "avg_duration_seconds": 45.3,
    "avg_scroll_depth": 62.5,
    "bounce_rate": 0.35,
    "conversion_rate": 0.08
  },
  "funnel": [
    { "section": "hero", "view_rate": 1.0 },
    { "section": "features", "view_rate": 0.78 },
    { "section": "pricing", "view_rate": 0.45 },
    { "section": "testimonials", "view_rate": 0.32 },
    { "section": "cta-bottom", "view_rate": 0.28 }
  ],
  "sections": [
    {
      "name": "hero",
      "view_rate": 1.0,
      "avg_view_duration": 8.5,
      "click_rate": 0.12,
      "top_clicks": [
        { "selector": "button.cta", "text": "Оставить заявку", "count": 150 },
        { "selector": "a.learn-more", "text": "Узнать больше", "count": 89 }
      ]
    },
    {
      "name": "features",
      "view_rate": 0.78,
      "avg_view_duration": 12.3,
      "click_rate": 0.05,
      "top_clicks": [
        { "selector": "div.feature-card:nth-child(1)", "text": "Быстрый старт", "count": 45 }
      ]
    },
    {
      "name": "pricing",
      "view_rate": 0.45,
      "avg_view_duration": 15.1,
      "click_rate": 0.18,
      "top_clicks": [
        { "selector": "button.plan-pro", "text": "Выбрать Pro", "count": 67 },
        { "selector": "button.plan-basic", "text": "Выбрать Basic", "count": 34 }
      ]
    }
  ],
  "friction_points": [
    {
      "type": "rage_click",
      "selector": "div.pricing-toggle",
      "text": "Ежемесячно / Ежегодно",
      "count": 23
    },
    {
      "type": "drop_off",
      "selector": "section.testimonials",
      "text": "Отзывы клиентов",
      "count": 0
    },
    {
      "type": "low_engagement",
      "selector": "section.partners",
      "text": "Наши партнёры",
      "count": 0
    }
  ],
  "device_breakdown": {
    "desktop": 750,
    "mobile": 420,
    "tablet": 80
  }
}
```

### 11.2 Шаблон промпта

```
Ты — эксперт по конверсии лендингов и UX-аналитике.
Проанализируй данные поведения пользователей на лендинге "{project}" за период {from} — {to} и дай конкретные рекомендации по улучшению конверсии.

Текущие показатели:
- Сессий: {total_sessions}, Bounce rate: {bounce_rate}%, Conversion rate: {conversion_rate}%
- Средняя глубина скролла: {avg_scroll_depth}%

Обрати внимание на:
1. Воронку секций — где происходит наибольший drop-off и почему
2. Фрикционные точки — rage-клики, элементы с низким engagement
3. Различия в поведении на desktop ({desktop}) и mobile ({mobile})
4. Какие секции привлекают больше всего внимания и кликов
5. Как улучшить path to conversion (текущий: {conversion_rate}%)

Дай 5-7 конкретных, приоритизированных рекомендаций с ожидаемым эффектом.

Данные аналитики (JSON):
```

---

## 12. Безопасность

### 12.1 Rate limiting публичных endpoints

| Параметр | Значение |
|----------|----------|
| Лимит | 30 запросов в секунду на IP |
| Алгоритм | Token bucket (`golang.org/x/time/rate`) |
| Хранение | In-memory map с TTL (очистка записей старше 10 минут) |
| Ответ при превышении | HTTP 429 + заголовок `Retry-After` |

Реализация: отдельный rate limiter для analytics endpoints (не смешивается с leads limiter).

### 12.2 CORS

- Публичные endpoints `/api/v1/public/analytics/*` — `Access-Control-Allow-Origin: *`
- Административные endpoints — без CORS (доступ через admin-панель на том же домене)
- Разрешённые методы: `POST, OPTIONS`
- Разрешённые заголовки: `Content-Type`

### 12.3 Валидация входных данных

| Поле | Ограничение |
|------|------------|
| project (slug) | Обязательное, 1-100 символов, `^[a-z0-9][a-z0-9-]*[a-z0-9]$` |
| session_id | Обязательное, 36 символов (UUID формат) |
| visitor_id | Обязательное, 36 символов (UUID формат) |
| events (batch) | Массив, 1-50 элементов |
| event_type | Одно из: pageview, scroll, click, hover, form_submit, form_focus, copy, section_view, rage_click, engagement_time |
| element_text | Максимум 500 символов |
| element_selector | Максимум 1000 символов |
| Общий размер тела запроса | Максимум 100 KB |

### 12.4 No PII

- Модуль НЕ собирает содержимое полей ввода (input value)
- Модуль НЕ собирает email, телефон, имя пользователя
- Скопированный текст: сохраняется только длина (`text_length`), не содержимое
- IP-адрес хранится в сессии, но не передаётся в admin UI по умолчанию

---

## 13. Конфигурация

### 13.1 AnalyticsConfig

```go
type AnalyticsConfig struct {
    // Buffer
    BufferMaxSize     int           `env:"ANALYTICS_BUFFER_MAX_SIZE" envDefault:"500"`
    BufferFlushInterval time.Duration `env:"ANALYTICS_BUFFER_FLUSH_INTERVAL" envDefault:"2s"`

    // Rate limiting
    RateLimitRPS      int           `env:"ANALYTICS_RATE_LIMIT_RPS" envDefault:"30"`

    // Retention
    RetentionDays     int           `env:"ANALYTICS_RETENTION_DAYS" envDefault:"90"`

    // Aggregation
    AggregationCron   string        `env:"ANALYTICS_AGGREGATION_CRON" envDefault:"0 3 * * *"`

    // Batch
    MaxBatchSize      int           `env:"ANALYTICS_MAX_BATCH_SIZE" envDefault:"50"`
    MaxRequestSize    int           `env:"ANALYTICS_MAX_REQUEST_SIZE" envDefault:"102400"` // 100 KB
}
```

---

## 14. Декомпозиция задач

> Статусы: `pending` | `in_progress` | `done` | `blocked`

### Фаза A: Бэкенд — ядро

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| A.1 | Миграция goose: таблицы `analytics_sessions`, `analytics_events` (partitioned), `analytics_aggregates` + индексы | Фаза 1B (основные миграции) | `pending` |
| A.2 | Domain-сущности (`internal/domain/analytics.go`): structs, constants, response-модели | — | `pending` |
| A.3 | Config: `AnalyticsConfig` (env vars) | — | `pending` |

### Фаза B: Бэкенд — repository

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| B.1 | Repository: `AnalyticsRepository` (`internal/repository/analytics_repo.go`): BatchInsertEvents (pgx.CopyFrom) | A.1, A.2 | `pending` |
| B.2 | Repository: UpsertSession, GetSessionByID, ListSessions, GetSessionEvents | A.1, A.2 | `pending` |
| B.3 | Repository: GetOverview, GetSectionAnalytics, GetExportData (aggregation queries) | A.1, A.2 | `pending` |
| B.4 | Repository: AggregateDay (ежедневная агрегация) | A.1, A.2 | `pending` |
| B.5 | Тесты: repository (unit) | B.1-B.4 | `pending` |

### Фаза C: Бэкенд — service + buffer

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| C.1 | EventBuffer: in-memory buffer с swap pattern и background flush | B.1 | `pending` |
| C.2 | Service: `AnalyticsService` — IngestEvents, UpdateSession | B.1, B.2, C.1 | `pending` |
| C.3 | Service: GetOverview, ListSessions, GetSessionDetail, GetSections, Export, AggregateDay | B.2-B.4 | `pending` |
| C.4 | Тесты: service (unit) + buffer (unit) | C.1-C.3 | `pending` |

### Фаза D: Бэкенд — API

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| D.1 | CORS + Rate limiting (30 rps) для analytics public endpoints | — | `pending` |
| D.2 | Handler: `PublicAnalyticsHandler` — IngestEvents, UpdateSession | C.2, D.1 | `pending` |
| D.3 | Handler: `AnalyticsHandler` (admin) — Overview, Sessions, SessionDetail, Sections, Export, Aggregate | C.3 | `pending` |
| D.4 | Обновление роутера: публичные + admin маршруты для analytics | D.2, D.3 | `pending` |
| D.5 | Тесты: API endpoints (integration) | D.4 | `pending` |

### Фаза E: JS SDK

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| E.1 | JS SDK (`web/public/js/analytics.js`): event tracking, element identification, batching, session lifecycle | D.4 | `pending` |
| E.2 | Отдача `analytics.js` как статического файла (embed или file server) | E.1 | `pending` |
| E.3 | Тесты: ручное тестирование SDK с тестовым лендингом | E.2 | `pending` |

### Фаза F: Web UI

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| F.1 | Страница `AnalyticsDashboard` — карточки метрик, фильтры | D.4 | `pending` |
| F.2 | Страница `AnalyticsSessions` — список сессий, пагинация | D.4 | `pending` |
| F.3 | Страница `AnalyticsSessionDetail` — timeline событий | D.4, F.2 | `pending` |
| F.4 | Страница `AnalyticsSections` — воронка, engagement | D.4 | `pending` |
| F.5 | Страница `AnalyticsExport` — AI-экспорт, JSON, промпт | D.4 | `pending` |
| F.6 | Навигация: раздел «Аналитика» в sidebar + вкладка на странице проекта | F.1-F.5 | `pending` |
| F.7 | Пересборка и тестирование embed.FS с новыми компонентами | F.6 | `pending` |

### Фаза G: Cron + maintenance

| # | Задача | Зависимость | Статус |
|---|--------|-------------|--------|
| G.1 | Cron-задача: ежедневная агрегация (03:00 UTC) | C.3 | `pending` |
| G.2 | Cron-задача: создание новых партиций (за месяц вперёд) | A.1 | `pending` |
| G.3 | Документация: инструкция по ручному удалению старых партиций | — | `pending` |

### Граф зависимостей

```
A.1 (миграция) ──┐
A.2 (domain)  ───┤
A.3 (config)  ───┤
                  ▼
         B.1-B.4 (repository)
                  │
                  ▼
         C.1 (buffer) + C.2-C.3 (service)
                  │
           ┌──────┼──────┐
           ▼      ▼      ▼
     D.1 (CORS) D.2   C.4 (тесты)
           │    (public handler)
           ▼      │
     D.3 (admin handler) ◄─┘
           │
           ▼
      D.4 (router)
           │
    ┌──────┼──────────┐
    ▼      ▼          ▼
  E.1   F.1-F.5    D.5
  (SDK) (web UI)   (тесты)
    │      │
    ▼      ▼
  E.2   F.6 (nav)
    │      │
    ▼      ▼
  E.3   F.7 (embed)

  G.1-G.3 (cron) — параллельно после C.3
```

**Критический путь**: A.1 → B.1 → C.1 → C.2 → D.2 → D.4 → F.1 → F.6 → F.7

**Параллельные ветки**:
- A.2 (domain) и A.3 (config) — можно начать сразу
- D.1 (CORS/rate limit) — параллельно с B.x/C.x
- E.x (JS SDK) и F.x (Web UI) — параллельно после D.4
- G.x (cron) — параллельно после C.3

---

## 15. Маппинг требований

Трассировка: каждое функциональное требование из бизнес-документа покрыто конкретным техническим решением.

| BR ID | Бизнес-требование | Техническое решение |
|-------|-------------------|---------------------|
| FR-A1.1 | Трекинг pageview | JS SDK: DOMContentLoaded → event_type='pageview', BatchInsert (раздел 6.2, 8.2) |
| FR-A1.2 | Трекинг scroll depth | JS SDK: scroll listener с порогами 25/50/75/100 (раздел 6.2) |
| FR-A1.3 | Трекинг click | JS SDK: click listener + element identification (раздел 6.2, 6.3) |
| FR-A1.4 | Трекинг hover >500ms | JS SDK: mouseenter + setTimeout 500ms (раздел 6.2) |
| FR-A1.5 | Трекинг form_focus | JS SDK: focusin listener (раздел 6.2) |
| FR-A1.6 | Трекинг form_submit | JS SDK: submit listener (раздел 6.2) |
| FR-A1.7 | Трекинг copy | JS SDK: copy event (раздел 6.2) |
| FR-A1.8 | Трекинг section_view | JS SDK: IntersectionObserver (раздел 6.2) |
| FR-A1.9 | Трекинг rage_click | JS SDK: 3+ clicks per 2s on same element (раздел 6.2) |
| FR-A1.10 | Трекинг engagement_time | JS SDK: periodic report every 30s (раздел 6.2) |
| FR-A2.1 | Автосоздание сессии | JS SDK: init при загрузке, POST /session (раздел 6.5) |
| FR-A2.2 | visitor_id (persistent) | JS SDK: localStorage, 365 дней (раздел 6.5) |
| FR-A2.3 | session_id (per visit) | JS SDK: sessionStorage, 30 мин таймаут (раздел 6.5) |
| FR-A2.4 | Device info | JS SDK: navigator/screen data → session (раздел 5.1) |
| FR-A2.5 | UTM-метки | JS SDK: URLSearchParams → session (раздел 5.1) |
| FR-A2.6 | Referrer | JS SDK: document.referrer → session (раздел 5.1) |
| FR-A2.7 | Heartbeat | JS SDK: POST /session каждые 30с (раздел 5.1, 6.5) |
| FR-A2.8 | Bounce detection | UpsertSession: is_bounce на основе событий/длительности (раздел 8.3) |
| FR-A2.9 | Conversion detection | UpsertSession: has_conversion при form_submit (раздел 8.3) |
| FR-A3.1-5 | Атрибуция контента | JS SDK: element identification (раздел 6.3) |
| FR-A4.1-5 | Дашборд | GET /analytics/overview, AnalyticsDashboard компонент (раздел 5.2, 10.1) |
| FR-A5.1-3 | Просмотр сессий | GET /analytics/sessions, AnalyticsSessions компонент (раздел 5.2, 10.2-10.3) |
| FR-A6.1-3 | Аналитика секций | GET /analytics/sections, AnalyticsSections компонент (раздел 5.2, 10.4) |
| FR-A7.1-4 | AI-экспорт | GET /analytics/export, AnalyticsExport компонент (раздел 5.2, 10.5, 11) |
| FR-A8.1-6 | JS SDK | analytics.js (раздел 6) |
| NFR-A1.1 | Batch insertion | pgx.CopyFrom (раздел 8.2) |
| NFR-A1.2 | Event buffer | In-memory swap pattern (раздел 7) |
| NFR-A2.1 | Партиционирование | PARTITION BY RANGE на created_at (раздел 3.2) |
| NFR-A2.2 | Retention 90 дней | DROP PARTITION cron (раздел 3.5) |
| NFR-A3.1 | Rate limit 30 rps | Token bucket middleware (раздел 12.1) |
| NFR-A3.3 | No PII | Валидация: не собирать input values (раздел 12.4) |

---

## 16. Ограничения и допущения

1. **Без session replay**: запись DOM-изменений — Post-MVP
2. **Без heatmaps**: визуализация кликов на скриншоте — Post-MVP
3. **Без A/B тестов**: сравнение вариантов лендинга — Post-MVP
4. **Без real-time**: дашборд работает на агрегатах, обновление ежедневно (+ ручной запуск)
5. **Без FK на events**: таблица `analytics_events` не имеет FK на `analytics_sessions` и `projects` (для производительности COPY protocol). Целостность обеспечивается на уровне приложения.
6. **Ручное управление партициями**: автоочистка партиций старше 90 дней — через ручной запуск или cron (Post-MVP для полной автоматизации)
7. **Один rate limiter**: 30 rps per IP фиксирован, не настраивается через admin-панель
8. **Без встроенного AI**: экспорт JSON для ручной загрузки в ChatGPT/Claude, автоанализ — Post-MVP
