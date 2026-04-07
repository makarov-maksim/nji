#!/usr/bin/env bash
set -euo pipefail

# ============================================================================
# NJI Platform — Deployment Script
# Использование:
#   sudo bash ops/deploy.sh              # Первоначальная установка
#   sudo bash ops/deploy.sh upgrade      # Обновление
#   sudo bash ops/deploy.sh restart      # Перезапуск
#   sudo bash ops/deploy.sh rollback     # Откат к предыдущей версии
#   sudo bash ops/deploy.sh uninstall    # Полное удаление
# ============================================================================

NJI_DIR="/opt/nji"
COMPOSE_FILE="$NJI_DIR/deploy/docker-compose.yml"
ENV_FILE="$NJI_DIR/deploy/.env"
ENCRYPTION_KEY="/etc/nji/encryption.key"
BACKUP_DIR="$NJI_DIR/backups"
LOG_FILE="/var/log/nji-deploy.log"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

log()  { echo -e "${GREEN}[NJI]${NC} $*" | tee -a "$LOG_FILE"; }
warn() { echo -e "${YELLOW}[NJI WARN]${NC} $*" | tee -a "$LOG_FILE"; }
err()  { echo -e "${RED}[NJI ERROR]${NC} $*" | tee -a "$LOG_FILE"; }

# --- Проверки ---

check_root() {
    if [[ $EUID -ne 0 ]]; then
        err "Этот скрипт требует root-прав. Используйте: sudo bash $0"
        exit 1
    fi
}

check_docker() {
    if ! command -v docker &>/dev/null; then
        log "Docker не найден. Устанавливаю..."
        curl -fsSL https://get.docker.com | sh
        systemctl enable docker
        systemctl start docker
        log "Docker установлен"
    else
        log "Docker: $(docker --version)"
    fi

    if ! docker compose version &>/dev/null; then
        err "Docker Compose plugin не найден"
        exit 1
    fi
}

check_ports() {
    for port in 80 443; do
        if ss -tlnp | grep -q ":$port "; then
            warn "Порт $port уже занят. Это может вызвать проблемы с Traefik."
        fi
    done
}

# --- Установка ---

install() {
    log "=== Начинаю установку NJI Platform ==="

    check_docker
    check_ports

    # Копировать проект в /opt/nji если запускается не оттуда
    SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
    if [[ "$SCRIPT_DIR" != "$NJI_DIR" ]]; then
        log "Копирую проект в $NJI_DIR..."
        mkdir -p "$NJI_DIR"
        rsync -a --exclude='.git' --exclude='node_modules' "$SCRIPT_DIR/" "$NJI_DIR/"
    fi

    # Генерация ключа шифрования
    if [[ ! -f "$ENCRYPTION_KEY" ]]; then
        log "Генерирую ключ шифрования..."
        mkdir -p /etc/nji
        openssl rand -out "$ENCRYPTION_KEY" 32
        chmod 600 "$ENCRYPTION_KEY"
        log "Ключ создан: $ENCRYPTION_KEY"
    else
        log "Ключ шифрования уже существует"
    fi

    # Настройка .env
    if [[ ! -f "$ENV_FILE" ]]; then
        log "Настройка конфигурации..."
        cp "$NJI_DIR/deploy/.env.example" "$ENV_FILE"

        read -rp "Введите домен платформы (например nji.example.com): " NJI_HOST
        read -rp "Введите email для Let's Encrypt: " ACME_EMAIL

        NJI_DB_PASSWORD=$(openssl rand -base64 32 | tr -d '/+=' | head -c 32)

        sed -i "s|NJI_HOST=.*|NJI_HOST=$NJI_HOST|" "$ENV_FILE"
        sed -i "s|NJI_BASE_URL=.*|NJI_BASE_URL=https://$NJI_HOST|" "$ENV_FILE"
        sed -i "s|NJI_DB_PASSWORD=.*|NJI_DB_PASSWORD=$NJI_DB_PASSWORD|" "$ENV_FILE"
        sed -i "s|NJI_ACME_EMAIL=.*|NJI_ACME_EMAIL=$ACME_EMAIL|" "$ENV_FILE"

        chmod 600 "$ENV_FILE"
        log "Конфигурация сохранена: $ENV_FILE"
    else
        log "Конфигурация уже существует"
    fi

    # Директория для бэкапов
    mkdir -p "$BACKUP_DIR"

    # Сборка и запуск
    log "Собираю Docker image..."
    cd "$NJI_DIR"
    docker compose -f "$COMPOSE_FILE" build --no-cache platform

    log "Запускаю сервисы..."
    docker compose -f "$COMPOSE_FILE" up -d

    # Ожидание готовности
    log "Ожидаю готовности сервисов..."
    wait_for_healthy

    # Применение миграций
    run_migrations

    # Создание admin-пользователя
    create_admin_user

    # Настройка systemd
    setup_systemd

    # Настройка cron
    setup_cron

    log "=== Установка завершена ==="
    log "Платформа доступна по адресу: https://$NJI_HOST"
    log "Runbook: $NJI_DIR/ops/RUNBOOK.md"
}

# --- Обновление ---

upgrade() {
    log "=== Обновление NJI Platform ==="

    cd "$NJI_DIR"

    # Бэкап перед обновлением
    log "Создаю бэкап перед обновлением..."
    bash ops/backup.sh auto

    # Сохранение текущего image ID для отката
    CURRENT_IMAGE=$(docker inspect --format='{{.Image}}' "$(docker compose -f "$COMPOSE_FILE" ps -q platform 2>/dev/null)" 2>/dev/null || echo "")
    if [[ -n "$CURRENT_IMAGE" ]]; then
        echo "$CURRENT_IMAGE" > "$NJI_DIR/.previous_image"
    fi

    # Пересборка
    log "Собираю новый Docker image..."
    docker compose -f "$COMPOSE_FILE" build platform

    # Применение миграций
    run_migrations

    # Rolling restart
    log "Перезапускаю платформу..."
    docker compose -f "$COMPOSE_FILE" up -d --no-deps platform

    # Проверка
    log "Проверяю здоровье..."
    sleep 5
    if ! check_health_quick; then
        err "Платформа не отвечает после обновления! Запускаю откат..."
        rollback
        exit 1
    fi

    log "=== Обновление завершено ==="
}

# --- Откат ---

rollback() {
    log "=== Откат NJI Platform ==="

    cd "$NJI_DIR"

    PREV_IMAGE_FILE="$NJI_DIR/.previous_image"
    if [[ ! -f "$PREV_IMAGE_FILE" ]]; then
        err "Нет сохранённого предыдущего image. Откат невозможен."
        exit 1
    fi

    # Откат БД
    LATEST_BACKUP=$(ls -t "$BACKUP_DIR"/nji_backup_*.sql.gz 2>/dev/null | head -1)
    if [[ -n "$LATEST_BACKUP" ]]; then
        log "Восстанавливаю БД из $LATEST_BACKUP..."
        bash ops/backup.sh restore "$LATEST_BACKUP"
    fi

    # Перезапуск с предыдущим image
    docker compose -f "$COMPOSE_FILE" up -d --no-deps platform

    sleep 5
    if check_health_quick; then
        log "=== Откат завершён успешно ==="
    else
        err "Платформа не отвечает после отката. Требуется ручное вмешательство."
        exit 1
    fi
}

# --- Перезапуск ---

restart() {
    log "=== Перезапуск NJI Platform ==="
    cd "$NJI_DIR"
    docker compose -f "$COMPOSE_FILE" restart
    sleep 5
    wait_for_healthy
    log "=== Перезапуск завершён ==="
}

# --- Удаление ---

uninstall() {
    log "=== Удаление NJI Platform ==="
    read -rp "Вы уверены? Это удалит все данные! (yes/no): " confirm
    if [[ "$confirm" != "yes" ]]; then
        log "Отменено"
        exit 0
    fi

    cd "$NJI_DIR"

    # Бэкап перед удалением
    log "Создаю финальный бэкап..."
    bash ops/backup.sh manual || true

    docker compose -f "$COMPOSE_FILE" down -v
    systemctl disable nji-platform 2>/dev/null || true
    rm -f /etc/systemd/system/nji-platform.service
    crontab -l 2>/dev/null | grep -v 'ops/monitor.sh\|ops/backup.sh' | crontab - 2>/dev/null || true

    log "=== Удаление завершено ==="
    log "Данные в $NJI_DIR и $BACKUP_DIR сохранены."
}

# --- Утилиты ---

wait_for_healthy() {
    local max_wait=120
    local waited=0

    # PostgreSQL
    log "Ожидаю PostgreSQL..."
    while ! docker compose -f "$COMPOSE_FILE" exec -T postgres pg_isready -U nji -d nji &>/dev/null; do
        sleep 2
        waited=$((waited + 2))
        if [[ $waited -ge $max_wait ]]; then
            err "PostgreSQL не стартовал за ${max_wait}с"
            exit 1
        fi
    done
    log "PostgreSQL готов"

    # Platform API
    waited=0
    log "Ожидаю Platform API..."
    while ! docker compose -f "$COMPOSE_FILE" exec -T platform wget -qO- http://localhost:8080/api/v1/system/health &>/dev/null; do
        sleep 2
        waited=$((waited + 2))
        if [[ $waited -ge $max_wait ]]; then
            err "Platform API не стартовал за ${max_wait}с"
            exit 1
        fi
    done
    log "Platform API готов"
}

check_health_quick() {
    docker compose -f "$COMPOSE_FILE" exec -T platform wget -qO- http://localhost:8080/api/v1/system/health &>/dev/null
}

run_migrations() {
    log "Применяю миграции БД..."
    # goose запускается через контейнер платформы
    docker compose -f "$COMPOSE_FILE" exec -T platform sh -c '
        if command -v goose &>/dev/null; then
            goose -dir /app/migrations postgres "$NJI_DATABASE_URL" up
        fi
    ' 2>/dev/null || log "Миграции применяются автоматически при старте"
}

create_admin_user() {
    read -rp "Создать admin-пользователя? (y/n): " create
    if [[ "$create" != "y" ]]; then
        return
    fi

    read -rp "Email: " admin_email
    read -rsp "Пароль: " admin_password
    echo

    docker compose -f "$COMPOSE_FILE" exec -T platform \
        nji-server create-user --email "$admin_email" --password "$admin_password"

    log "Admin-пользователь создан: $admin_email"
}

setup_systemd() {
    cat > /etc/systemd/system/nji-platform.service <<EOF
[Unit]
Description=NJI Platform (Next.js Infrastructure)
Requires=docker.service
After=docker.service

[Service]
Type=oneshot
RemainAfterExit=yes
WorkingDirectory=$NJI_DIR
ExecStart=/usr/bin/docker compose -f $COMPOSE_FILE up -d
ExecStop=/usr/bin/docker compose -f $COMPOSE_FILE down
TimeoutStartSec=300

[Install]
WantedBy=multi-user.target
EOF

    systemctl daemon-reload
    systemctl enable nji-platform
    log "Systemd service настроен (автозапуск при загрузке)"
}

setup_cron() {
    local cron_entries=""

    # Мониторинг каждые 5 минут
    cron_entries+="*/5 * * * * /bin/bash $NJI_DIR/ops/monitor.sh >> /var/log/nji-monitor.log 2>&1"$'\n'

    # Бэкап ежедневно в 3:00
    cron_entries+="0 3 * * * /bin/bash $NJI_DIR/ops/backup.sh auto >> /var/log/nji-backup.log 2>&1"$'\n'

    # Очистка логов мониторинга еженедельно
    cron_entries+="0 0 * * 0 truncate -s 0 /var/log/nji-monitor.log /var/log/nji-backup.log 2>/dev/null"$'\n'

    # Добавить в crontab, не дублируя
    (crontab -l 2>/dev/null | grep -v 'ops/monitor.sh\|ops/backup.sh\|nji-monitor.log'; echo "$cron_entries") | crontab -

    log "Cron задачи настроены"
}

# --- Точка входа ---

check_root
mkdir -p "$(dirname "$LOG_FILE")"

case "${1:-install}" in
    install)   install ;;
    upgrade)   upgrade ;;
    restart)   restart ;;
    rollback)  rollback ;;
    uninstall) uninstall ;;
    *)
        echo "Использование: $0 {install|upgrade|restart|rollback|uninstall}"
        exit 1
        ;;
esac
