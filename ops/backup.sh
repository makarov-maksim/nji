#!/usr/bin/env bash
set -euo pipefail

# ============================================================================
# NJI Platform — Backup & Restore
# Использование:
#   bash ops/backup.sh auto                    # Авто-бэкап с ротацией (для cron)
#   bash ops/backup.sh manual                  # Ручной бэкап (без ротации)
#   bash ops/backup.sh restore <file.sql.gz>   # Восстановление из бэкапа
#   bash ops/backup.sh list                    # Список бэкапов
# ============================================================================

NJI_DIR="/opt/nji"
COMPOSE_FILE="$NJI_DIR/deploy/docker-compose.yml"
BACKUP_DIR="$NJI_DIR/backups"
RETENTION_DAYS=7

RED='\033[0;31m'
GREEN='\033[0;32m'
NC='\033[0m'

log() { echo -e "${GREEN}[BACKUP]${NC} $(date '+%Y-%m-%d %H:%M:%S') $*"; }
err() { echo -e "${RED}[BACKUP ERROR]${NC} $(date '+%Y-%m-%d %H:%M:%S') $*"; }

mkdir -p "$BACKUP_DIR"

# --- Бэкап ---

do_backup() {
    local suffix="${1:-}"
    local timestamp
    timestamp=$(date +%Y%m%d_%H%M%S)
    local filename="nji_backup_${timestamp}${suffix}.sql.gz"
    local filepath="$BACKUP_DIR/$filename"

    log "Создаю бэкап: $filename"

    # pg_dump через Docker
    docker compose -f "$COMPOSE_FILE" exec -T postgres \
        pg_dump -U nji -d nji --clean --if-exists | gzip > "$filepath"

    local size
    size=$(du -sh "$filepath" | cut -f1)
    log "Бэкап создан: $filepath ($size)"

    # Бэкап конфигурации
    local config_backup="$BACKUP_DIR/nji_config_${timestamp}.tar.gz"
    tar czf "$config_backup" \
        -C "$NJI_DIR" deploy/.env \
        -C / etc/nji/encryption.key \
        2>/dev/null || true

    log "Конфигурация сохранена: $config_backup"

    echo "$filepath"
}

# --- Авто-бэкап ---

cmd_auto() {
    do_backup "_auto"

    # Ротация: удалить бэкапы старше RETENTION_DAYS
    log "Ротация бэкапов (хранить $RETENTION_DAYS дней)..."
    find "$BACKUP_DIR" -name "nji_backup_*_auto.sql.gz" -mtime +$RETENTION_DAYS -delete 2>/dev/null || true
    find "$BACKUP_DIR" -name "nji_config_*.tar.gz" -mtime +$RETENTION_DAYS -delete 2>/dev/null || true

    local count
    count=$(find "$BACKUP_DIR" -name "nji_backup_*.sql.gz" | wc -l)
    log "Всего бэкапов: $count"
}

# --- Ручной бэкап ---

cmd_manual() {
    do_backup "_manual"
}

# --- Восстановление ---

cmd_restore() {
    local backup_file="$1"

    if [[ ! -f "$backup_file" ]]; then
        # Попробовать найти в директории бэкапов
        if [[ -f "$BACKUP_DIR/$backup_file" ]]; then
            backup_file="$BACKUP_DIR/$backup_file"
        else
            err "Файл не найден: $backup_file"
            exit 1
        fi
    fi

    log "Восстанавливаю из: $backup_file"

    # Подтверждение
    read -rp "Это перезапишет текущую БД. Продолжить? (yes/no): " confirm
    if [[ "$confirm" != "yes" ]]; then
        log "Отменено"
        exit 0
    fi

    # Создать бэкап текущего состояния
    log "Создаю бэкап текущего состояния перед восстановлением..."
    do_backup "_pre_restore"

    # Восстановление
    log "Восстанавливаю..."
    gunzip -c "$backup_file" | docker compose -f "$COMPOSE_FILE" exec -T postgres \
        psql -U nji -d nji --single-transaction

    log "Восстановление завершено"

    # Перезапуск платформы для сброса кешей
    log "Перезапускаю платформу..."
    docker compose -f "$COMPOSE_FILE" restart platform
    sleep 5
    log "Готово"
}

# --- Список ---

cmd_list() {
    echo "Бэкапы в $BACKUP_DIR:"
    echo ""

    if [[ -z "$(ls -A "$BACKUP_DIR" 2>/dev/null)" ]]; then
        echo "  (пусто)"
        return
    fi

    printf "%-50s %10s %s\n" "ФАЙЛ" "РАЗМЕР" "ДАТА"
    printf "%-50s %10s %s\n" "----" "------" "----"

    find "$BACKUP_DIR" -name "nji_backup_*.sql.gz" -printf '%f\t%s\t%TY-%Tm-%Td %TH:%TM\n' 2>/dev/null | \
        sort -r | \
        while IFS=$'\t' read -r name size date; do
            local human_size
            if [[ "$size" -gt 1048576 ]]; then
                human_size="$(( size / 1048576 ))MB"
            elif [[ "$size" -gt 1024 ]]; then
                human_size="$(( size / 1024 ))KB"
            else
                human_size="${size}B"
            fi
            printf "%-50s %10s %s\n" "$name" "$human_size" "$date"
        done
}

# --- Точка входа ---

case "${1:-auto}" in
    auto)    cmd_auto ;;
    manual)  cmd_manual ;;
    restore) cmd_restore "${2:-}" ;;
    list)    cmd_list ;;
    *)
        echo "Использование: $0 {auto|manual|restore <file>|list}"
        exit 1
        ;;
esac
