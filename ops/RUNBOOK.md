# NJI Operations Runbook

> Руководство по развёртыванию, эксплуатации и диагностике платформы next_js_infra.

---

## 1. Первоначальное развёртывание

### 1.1 Требования к серверу

| Параметр | Минимум | Рекомендуется |
|----------|---------|---------------|
| CPU | 2 vCPU | 4+ vCPU |
| RAM | 4 GB | 8+ GB |
| Диск | 40 GB SSD | 100+ GB SSD |
| ОС | Ubuntu 22.04 / Debian 12 | Ubuntu 24.04 |
| Порты | 80, 443 открыты | + 22 (SSH) |

### 1.2 Автоматический деплой

```bash
ssh user@server
git clone https://github.com/<user>/next_js_infra.git
cd next_js_infra
sudo bash ops/deploy.sh
```

Скрипт выполнит:
1. Установку Docker (если отсутствует)
2. Генерацию ключа шифрования
3. Настройку `.env` (интерактивно)
4. Сборку и запуск платформы
5. Создание admin-пользователя
6. Настройку systemd для автозапуска
7. Настройку cron для мониторинга и бэкапов

### 1.3 Проверка после деплоя

```bash
# Статус сервисов
sudo bash ops/health.sh status

# Проверка всех компонентов
sudo bash ops/health.sh check

# Проверка доступности извне
curl -s https://<NJI_HOST>/api/v1/system/health
```

---

## 2. Обновление платформы

```bash
cd /opt/nji
git pull origin main
sudo bash ops/deploy.sh upgrade
```

Процесс:
1. Пересборка Docker image
2. Применение миграций БД
3. Rolling restart платформы
4. Проверка здоровья

Откат:
```bash
sudo bash ops/deploy.sh rollback
```

---

## 3. Диагностика

### 3.1 Быстрая диагностика

```bash
sudo bash ops/health.sh diagnose
```

Выводит: статус всех контейнеров, использование ресурсов, состояние БД, диск, сеть, последние ошибки в логах.

### 3.2 Логи

```bash
# Логи платформы
sudo bash ops/health.sh logs platform

# Логи Traefik
sudo bash ops/health.sh logs traefik

# Логи PostgreSQL
sudo bash ops/health.sh logs postgres

# Логи конкретного приложения
sudo bash ops/health.sh logs app <project-name>

# Поиск ошибок за последний час
sudo bash ops/health.sh errors
```

### 3.3 Типичные проблемы

| Симптом | Команда диагностики | Решение |
|---------|---------------------|---------|
| 502 Bad Gateway | `ops/health.sh check traefik` | Проверить labels контейнеров, рестарт Traefik |
| SSL не работает | `ops/health.sh check ssl <domain>` | Проверить DNS, порт 80 открыт для ACME |
| Деплой зависает | `ops/health.sh check builds` | Проверить свободное место, OOM killer |
| БД недоступна | `ops/health.sh check db` | Проверить pg_isready, свободное место |
| Контейнер падает | `ops/health.sh check app <name>` | Проверить логи, OOM, health endpoint |
| Высокий CPU | `ops/health.sh top` | Найти контейнер, проверить лимиты |

---

## 4. Мониторинг

### 4.1 Cron-мониторинг

Автоматически настраивается при деплое:
```
*/5 * * * * /opt/nji/ops/monitor.sh
```

Проверяет:
- Все контейнеры запущены
- HTTP health endpoints отвечают
- Диск < 90%
- RAM < 90%
- SSL сертификаты не истекают < 7 дней

При проблемах — отправляет уведомление через webhook/email.

### 4.2 Ручной мониторинг

```bash
# Ресурсы всех контейнеров
sudo bash ops/health.sh top

# Использование диска
sudo bash ops/health.sh disk

# Статус SSL-сертификатов
sudo bash ops/health.sh ssl
```

---

## 5. Бэкапы

### 5.1 Автоматические бэкапы

Cron (настраивается при деплое):
```
0 3 * * * /opt/nji/ops/backup.sh auto
```

Хранятся в `/opt/nji/backups/`, ротация — 7 дней.

### 5.2 Ручной бэкап

```bash
sudo bash ops/backup.sh manual
```

### 5.3 Восстановление

```bash
sudo bash ops/backup.sh restore <backup-file.sql.gz>
```

---

## 6. Масштабирование

### 6.1 Увеличение лимитов

```bash
# Редактировать .env
vim /opt/nji/deploy/.env

# Перезапуск
cd /opt/nji && sudo bash ops/deploy.sh restart
```

### 6.2 Очистка

```bash
# Удалить неиспользуемые Docker images
sudo bash ops/health.sh cleanup images

# Удалить старые логи сборки из БД
sudo bash ops/health.sh cleanup logs

# Полная очистка (images + volumes неактивных проектов)
sudo bash ops/health.sh cleanup all
```
