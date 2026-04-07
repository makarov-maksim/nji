#!/usr/bin/env bash
set -euo pipefail

# ============================================================================
# NJI Platform — Cron Monitor
# Запускается каждые 5 минут через cron.
# Проверяет здоровье и отправляет уведомления при проблемах.
# ============================================================================

NJI_DIR="/opt/nji"
COMPOSE_FILE="$NJI_DIR/deploy/docker-compose.yml"
ENV_FILE="$NJI_DIR/deploy/.env"
STATE_FILE="/tmp/nji-monitor-state"
ALERT_COOLDOWN=1800  # 30 минут между одинаковыми алертами

# Загрузить .env для webhook URL
if [[ -f "$ENV_FILE" ]]; then
    # shellcheck source=/dev/null
    source "$ENV_FILE" 2>/dev/null || true
fi

WEBHOOK_URL="${NJI_WEBHOOK_URL:-}"
TIMESTAMP=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
ALERTS=()

# --- Утилиты ---

add_alert() {
    local severity="$1"
    local message="$2"
    ALERTS+=("[$severity] $message")
    echo "$(date) [$severity] $message"
}

should_alert() {
    local key="$1"
    local hash
    hash=$(echo "$key" | md5sum | cut -d' ' -f1)
    local state_key="alert_${hash}"

    if [[ -f "$STATE_FILE" ]]; then
        local last_alert
        last_alert=$(grep "^$state_key=" "$STATE_FILE" 2>/dev/null | cut -d= -f2 || echo 0)
        local now
        now=$(date +%s)
        if [[ $((now - last_alert)) -lt $ALERT_COOLDOWN ]]; then
            return 1
        fi
    fi

    # Записать время алерта
    touch "$STATE_FILE"
    if grep -q "^$state_key=" "$STATE_FILE" 2>/dev/null; then
        sed -i "s/^$state_key=.*/$state_key=$(date +%s)/" "$STATE_FILE"
    else
        echo "$state_key=$(date +%s)" >> "$STATE_FILE"
    fi
    return 0
}

send_notification() {
    local message="$1"

    # Webhook
    if [[ -n "$WEBHOOK_URL" ]]; then
        curl -sf -X POST "$WEBHOOK_URL" \
            -H "Content-Type: application/json" \
            -d "{\"event\":\"monitor_alert\",\"project\":\"nji-platform\",\"message\":\"$message\",\"timestamp\":\"$TIMESTAMP\"}" \
            --max-time 10 &>/dev/null || true
    fi
}

# --- Проверки ---

check_containers() {
    # Проверка платформенных контейнеров
    for svc in platform postgres traefik; do
        local status
        status=$(docker compose -f "$COMPOSE_FILE" ps --format '{{.Status}}' "$svc" 2>/dev/null | head -1)
        if [[ -z "$status" ]] || ! echo "$status" | grep -qi "up"; then
            if should_alert "container_$svc"; then
                add_alert "CRITICAL" "Контейнер $svc не работает: $status"
            fi
        fi
    done

    # Проверка app-контейнеров
    docker ps --filter "label=nji.project" --format '{{.Names}}\t{{.Status}}' 2>/dev/null | while IFS=$'\t' read -r name status; do
        if ! echo "$status" | grep -q "Up"; then
            if should_alert "container_$name"; then
                add_alert "WARNING" "Контейнер $name не работает: $status"
            fi
        fi

        # Проверка рестартов
        local restarts
        restarts=$(docker inspect --format='{{.RestartCount}}' "$name" 2>/dev/null || echo 0)
        if [[ "$restarts" -gt 5 ]]; then
            if should_alert "restarts_$name"; then
                add_alert "WARNING" "Контейнер $name: $restarts рестартов"
            fi
        fi
    done
}

check_health_endpoint() {
    local health
    health=$(docker compose -f "$COMPOSE_FILE" exec -T platform \
        wget -qO- --timeout=10 http://localhost:8080/api/v1/system/health 2>/dev/null || echo "")

    if ! echo "$health" | grep -q '"ok"'; then
        if should_alert "platform_health"; then
            add_alert "CRITICAL" "Platform API health check провален"
        fi
    fi
}

check_disk() {
    local usage
    usage=$(df / | awk 'NR==2 {print $5}' | tr -d '%')

    if [[ "$usage" -gt 95 ]]; then
        if should_alert "disk_critical"; then
            add_alert "CRITICAL" "Диск заполнен на ${usage}%"
        fi
    elif [[ "$usage" -gt 90 ]]; then
        if should_alert "disk_warning"; then
            add_alert "WARNING" "Диск заполнен на ${usage}%"
        fi
    fi
}

check_memory() {
    local percent
    percent=$(free | awk 'NR==2 {printf "%d", $3/$2*100}')

    if [[ "$percent" -gt 95 ]]; then
        if should_alert "memory_critical"; then
            add_alert "CRITICAL" "RAM: ${percent}% использовано"
        fi
    elif [[ "$percent" -gt 90 ]]; then
        if should_alert "memory_warning"; then
            add_alert "WARNING" "RAM: ${percent}% использовано"
        fi
    fi
}

check_ssl_expiry() {
    local domains
    domains=$(docker compose -f "$COMPOSE_FILE" exec -T postgres \
        psql -U nji -d nji -t -c "SELECT domain FROM domains LIMIT 20;" 2>/dev/null | tr -d ' ')

    while IFS= read -r domain; do
        [[ -z "$domain" ]] && continue

        local expiry_epoch
        expiry_epoch=$(echo | openssl s_client -servername "$domain" -connect "$domain":443 2>/dev/null | \
            openssl x509 -noout -enddate 2>/dev/null | cut -d= -f2 | \
            xargs -I{} date -d '{}' +%s 2>/dev/null || echo 0)

        if [[ "$expiry_epoch" -gt 0 ]]; then
            local now_epoch days_left
            now_epoch=$(date +%s)
            days_left=$(( (expiry_epoch - now_epoch) / 86400 ))

            if [[ $days_left -lt 3 ]]; then
                if should_alert "ssl_$domain"; then
                    add_alert "CRITICAL" "SSL $domain истечёт через $days_left дней"
                fi
            elif [[ $days_left -lt 7 ]]; then
                if should_alert "ssl_$domain"; then
                    add_alert "WARNING" "SSL $domain истечёт через $days_left дней"
                fi
            fi
        fi
    done <<< "$domains"
}

check_db_connections() {
    local connections
    connections=$(docker compose -f "$COMPOSE_FILE" exec -T postgres \
        psql -U nji -d nji -t -c "SELECT count(*) FROM pg_stat_activity WHERE datname='nji';" 2>/dev/null | tr -d ' ')

    if [[ "${connections:-0}" -gt 18 ]]; then
        if should_alert "db_connections"; then
            add_alert "WARNING" "PostgreSQL: $connections активных подключений (лимит 20)"
        fi
    fi
}

# --- Основной цикл ---

check_containers
check_health_endpoint
check_disk
check_memory
check_ssl_expiry
check_db_connections

# Отправка алертов
if [[ ${#ALERTS[@]} -gt 0 ]]; then
    alert_text=""
    for alert in "${ALERTS[@]}"; do
        alert_text+="$alert\n"
    done
    send_notification "$(echo -e "$alert_text")"
fi
