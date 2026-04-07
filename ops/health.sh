#!/usr/bin/env bash
set -euo pipefail

# ============================================================================
# NJI Platform — Health Check & Diagnostics
# Использование:
#   bash ops/health.sh status              # Статус всех сервисов
#   bash ops/health.sh check               # Полная проверка здоровья
#   bash ops/health.sh check db            # Проверка PostgreSQL
#   bash ops/health.sh check traefik       # Проверка Traefik
#   bash ops/health.sh check ssl <domain>  # Проверка SSL сертификата
#   bash ops/health.sh check app <name>    # Проверка приложения
#   bash ops/health.sh check builds        # Проверка сборок
#   bash ops/health.sh diagnose            # Полная диагностика
#   bash ops/health.sh logs <service>      # Логи сервиса
#   bash ops/health.sh errors              # Ошибки за последний час
#   bash ops/health.sh top                 # Ресурсы контейнеров
#   bash ops/health.sh disk               # Использование диска
#   bash ops/health.sh ssl                 # Статус SSL сертификатов
#   bash ops/health.sh cleanup <type>      # Очистка (images|logs|all)
# ============================================================================

NJI_DIR="/opt/nji"
COMPOSE_FILE="$NJI_DIR/deploy/docker-compose.yml"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

ok()   { echo -e "  ${GREEN}✓${NC} $*"; }
fail() { echo -e "  ${RED}✗${NC} $*"; }
warn() { echo -e "  ${YELLOW}!${NC} $*"; }
info() { echo -e "  ${BLUE}ℹ${NC} $*"; }
header() { echo -e "\n${BLUE}=== $* ===${NC}"; }

# --- Статус ---

cmd_status() {
    header "Статус сервисов NJI"
    docker compose -f "$COMPOSE_FILE" ps --format "table {{.Name}}\t{{.Status}}\t{{.Ports}}"

    header "Контейнеры приложений"
    docker ps --filter "label=nji.project" --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}" 2>/dev/null || info "Нет запущенных приложений"
}

# --- Проверки ---

cmd_check() {
    local target="${1:-all}"

    case "$target" in
        all)
            check_docker
            check_db
            check_platform
            check_traefik
            check_disk
            check_memory
            check_apps
            ;;
        db)       check_db ;;
        traefik)  check_traefik ;;
        ssl)      check_ssl_cert "${2:-}" ;;
        app)      check_app "${2:-}" ;;
        builds)   check_builds ;;
        *)        echo "Неизвестная проверка: $target" ;;
    esac
}

check_docker() {
    header "Docker"
    if docker info &>/dev/null; then
        ok "Docker daemon работает"
        local docker_version
        docker_version=$(docker version --format '{{.Server.Version}}' 2>/dev/null)
        info "Версия: $docker_version"
    else
        fail "Docker daemon не отвечает"
    fi
}

check_db() {
    header "PostgreSQL"

    local pg_container
    pg_container=$(docker compose -f "$COMPOSE_FILE" ps -q postgres 2>/dev/null)

    if [[ -z "$pg_container" ]]; then
        fail "Контейнер PostgreSQL не найден"
        return
    fi

    if docker compose -f "$COMPOSE_FILE" exec -T postgres pg_isready -U nji -d nji &>/dev/null; then
        ok "PostgreSQL принимает соединения"
    else
        fail "PostgreSQL не отвечает"
        return
    fi

    # Размер БД
    local db_size
    db_size=$(docker compose -f "$COMPOSE_FILE" exec -T postgres \
        psql -U nji -d nji -t -c "SELECT pg_size_pretty(pg_database_size('nji'));" 2>/dev/null | tr -d ' ')
    info "Размер БД: $db_size"

    # Количество подключений
    local connections
    connections=$(docker compose -f "$COMPOSE_FILE" exec -T postgres \
        psql -U nji -d nji -t -c "SELECT count(*) FROM pg_stat_activity WHERE datname='nji';" 2>/dev/null | tr -d ' ')
    info "Активных подключений: $connections"

    # Количество проектов
    local projects
    projects=$(docker compose -f "$COMPOSE_FILE" exec -T postgres \
        psql -U nji -d nji -t -c "SELECT count(*) FROM projects;" 2>/dev/null | tr -d ' ')
    info "Проектов: $projects"

    # Количество деплоев
    local deploys
    deploys=$(docker compose -f "$COMPOSE_FILE" exec -T postgres \
        psql -U nji -d nji -t -c "SELECT count(*) FROM deployments;" 2>/dev/null | tr -d ' ')
    info "Деплоев: $deploys"
}

check_platform() {
    header "Platform API"

    local health
    health=$(docker compose -f "$COMPOSE_FILE" exec -T platform \
        wget -qO- http://localhost:8080/api/v1/system/health 2>/dev/null || echo "")

    if echo "$health" | grep -q '"ok"'; then
        ok "Platform API здорова"
    else
        fail "Platform API не отвечает"
        # Показать последние логи
        info "Последние логи:"
        docker compose -f "$COMPOSE_FILE" logs --tail=10 platform 2>/dev/null | tail -5
    fi
}

check_traefik() {
    header "Traefik"

    local traefik_container
    traefik_container=$(docker compose -f "$COMPOSE_FILE" ps -q traefik 2>/dev/null)

    if [[ -z "$traefik_container" ]]; then
        fail "Контейнер Traefik не найден"
        return
    fi

    local status
    status=$(docker inspect --format='{{.State.Status}}' "$traefik_container" 2>/dev/null)
    if [[ "$status" == "running" ]]; then
        ok "Traefik работает"
    else
        fail "Traefik не запущен (статус: $status)"
        return
    fi

    # Проверка портов
    if ss -tlnp | grep -q ":80 "; then
        ok "Порт 80 слушается"
    else
        fail "Порт 80 не слушается"
    fi

    if ss -tlnp | grep -q ":443 "; then
        ok "Порт 443 слушается"
    else
        fail "Порт 443 не слушается"
    fi

    # Ошибки в логах Traefik
    local errors
    errors=$(docker compose -f "$COMPOSE_FILE" logs --tail=100 traefik 2>/dev/null | grep -ci 'error\|ERR' || true)
    if [[ "$errors" -gt 0 ]]; then
        warn "Найдено $errors ошибок в последних 100 строках логов Traefik"
    else
        ok "Нет ошибок в логах"
    fi
}

check_ssl_cert() {
    local domain="$1"
    if [[ -z "$domain" ]]; then
        # Прочитать домен из .env
        domain=$(grep '^NJI_HOST=' "$NJI_DIR/deploy/.env" 2>/dev/null | cut -d= -f2)
    fi

    if [[ -z "$domain" ]]; then
        fail "Домен не указан. Использование: health.sh check ssl <domain>"
        return
    fi

    header "SSL сертификат: $domain"

    local expiry
    expiry=$(echo | openssl s_client -servername "$domain" -connect "$domain":443 2>/dev/null | \
        openssl x509 -noout -enddate 2>/dev/null | cut -d= -f2)

    if [[ -z "$expiry" ]]; then
        fail "Не удалось получить SSL сертификат для $domain"
        return
    fi

    ok "Сертификат действителен"
    info "Истекает: $expiry"

    local expiry_epoch
    expiry_epoch=$(date -d "$expiry" +%s 2>/dev/null || date -j -f "%b %d %T %Y %Z" "$expiry" +%s 2>/dev/null || echo 0)
    local now_epoch
    now_epoch=$(date +%s)
    local days_left=$(( (expiry_epoch - now_epoch) / 86400 ))

    if [[ $days_left -lt 7 ]]; then
        fail "Сертификат истечёт через $days_left дней!"
    elif [[ $days_left -lt 30 ]]; then
        warn "Сертификат истечёт через $days_left дней"
    else
        ok "Осталось $days_left дней"
    fi
}

check_disk() {
    header "Диск"

    local usage
    usage=$(df -h / | awk 'NR==2 {print $5}' | tr -d '%')
    local available
    available=$(df -h / | awk 'NR==2 {print $4}')

    if [[ "$usage" -gt 90 ]]; then
        fail "Диск заполнен на ${usage}% (свободно: $available)"
    elif [[ "$usage" -gt 80 ]]; then
        warn "Диск заполнен на ${usage}% (свободно: $available)"
    else
        ok "Диск: ${usage}% использовано (свободно: $available)"
    fi

    # Docker disk usage
    local docker_size
    docker_size=$(docker system df --format '{{.Size}}' 2>/dev/null | head -1)
    info "Docker images: $docker_size"
}

check_memory() {
    header "Память"

    local total used percent
    read -r total used <<< "$(free -m | awk 'NR==2 {print $2, $3}')"
    percent=$((used * 100 / total))

    if [[ "$percent" -gt 90 ]]; then
        fail "RAM: ${percent}% (${used}MB / ${total}MB)"
    elif [[ "$percent" -gt 80 ]]; then
        warn "RAM: ${percent}% (${used}MB / ${total}MB)"
    else
        ok "RAM: ${percent}% (${used}MB / ${total}MB)"
    fi
}

check_apps() {
    header "Приложения"

    local containers
    containers=$(docker ps --filter "label=nji.project" --format '{{.Names}}\t{{.Status}}' 2>/dev/null)

    if [[ -z "$containers" ]]; then
        info "Нет запущенных приложений"
        return
    fi

    while IFS=$'\t' read -r name status; do
        if echo "$status" | grep -q "Up"; then
            ok "$name: $status"
        else
            fail "$name: $status"
        fi
    done <<< "$containers"
}

check_app() {
    local name="$1"
    if [[ -z "$name" ]]; then
        fail "Имя приложения не указано"
        return
    fi

    header "Приложение: $name"

    local container
    container=$(docker ps -q --filter "name=nji-app-$name" 2>/dev/null | head -1)

    if [[ -z "$container" ]]; then
        fail "Контейнер nji-app-$name не найден"
        return
    fi

    # Статус
    local status
    status=$(docker inspect --format='{{.State.Status}}' "$container")
    if [[ "$status" == "running" ]]; then
        ok "Контейнер запущен"
    else
        fail "Статус: $status"
    fi

    # Ресурсы
    local stats
    stats=$(docker stats --no-stream --format "{{.CPUPerc}}\t{{.MemUsage}}\t{{.NetIO}}" "$container" 2>/dev/null)
    if [[ -n "$stats" ]]; then
        IFS=$'\t' read -r cpu mem net <<< "$stats"
        info "CPU: $cpu | RAM: $mem | Network: $net"
    fi

    # Uptime
    local started
    started=$(docker inspect --format='{{.State.StartedAt}}' "$container" 2>/dev/null)
    info "Запущен: $started"

    # Рестарты
    local restarts
    restarts=$(docker inspect --format='{{.RestartCount}}' "$container" 2>/dev/null)
    if [[ "$restarts" -gt 0 ]]; then
        warn "Рестартов: $restarts"
    else
        ok "Рестартов: 0"
    fi

    # Последние логи
    info "Последние 5 строк логов:"
    docker logs --tail=5 "$container" 2>&1 | sed 's/^/    /'
}

check_builds() {
    header "Сборки"

    # Активные сборки
    local building
    building=$(docker compose -f "$COMPOSE_FILE" exec -T postgres \
        psql -U nji -d nji -t -c "SELECT count(*) FROM deployments WHERE status IN ('pending', 'building');" 2>/dev/null | tr -d ' ')

    if [[ "${building:-0}" -gt 0 ]]; then
        warn "Активных сборок: $building"
    else
        ok "Нет активных сборок"
    fi

    # Последние неудачные
    local failed
    failed=$(docker compose -f "$COMPOSE_FILE" exec -T postgres \
        psql -U nji -d nji -t -c "SELECT count(*) FROM deployments WHERE status = 'failed' AND created_at > now() - interval '24 hours';" 2>/dev/null | tr -d ' ')

    if [[ "${failed:-0}" -gt 0 ]]; then
        warn "Неудачных деплоев за 24ч: $failed"
    else
        ok "Нет неудачных деплоев за 24ч"
    fi
}

# --- Диагностика ---

cmd_diagnose() {
    header "ПОЛНАЯ ДИАГНОСТИКА NJI PLATFORM"
    echo "Дата: $(date)"
    echo "Хост: $(hostname)"
    echo "Uptime: $(uptime -p 2>/dev/null || uptime)"

    check_docker
    check_db
    check_platform
    check_traefik
    check_disk
    check_memory
    check_apps

    header "Docker Networks"
    docker network ls --filter "name=nji" --format "table {{.Name}}\t{{.Driver}}\t{{.Scope}}" 2>/dev/null

    header "Docker Volumes"
    docker volume ls --filter "name=nji\|pg-data\|traefik\|build-cache" --format "table {{.Name}}\t{{.Driver}}" 2>/dev/null

    header "Последние ошибки (platform, 1 час)"
    docker compose -f "$COMPOSE_FILE" logs --since=1h platform 2>/dev/null | grep -i 'error\|ERR\|panic\|fatal' | tail -10 || info "Ошибок нет"
}

# --- Логи ---

cmd_logs() {
    local service="${1:-platform}"
    local lines="${2:-100}"

    case "$service" in
        platform|traefik|postgres)
            docker compose -f "$COMPOSE_FILE" logs --tail="$lines" -f "$service"
            ;;
        app)
            local name="${2:-}"
            if [[ -z "$name" ]]; then
                echo "Использование: health.sh logs app <project-name>"
                exit 1
            fi
            docker logs --tail=100 -f "nji-app-$name" 2>&1
            ;;
        *)
            echo "Доступные сервисы: platform, traefik, postgres, app <name>"
            ;;
    esac
}

# --- Ошибки ---

cmd_errors() {
    header "Ошибки за последний час"

    echo -e "\n${BLUE}--- Platform ---${NC}"
    docker compose -f "$COMPOSE_FILE" logs --since=1h platform 2>/dev/null | \
        grep -i 'error\|ERR\|panic\|fatal' | tail -20 || echo "  Ошибок нет"

    echo -e "\n${BLUE}--- Traefik ---${NC}"
    docker compose -f "$COMPOSE_FILE" logs --since=1h traefik 2>/dev/null | \
        grep -i 'error\|ERR' | tail -10 || echo "  Ошибок нет"

    echo -e "\n${BLUE}--- PostgreSQL ---${NC}"
    docker compose -f "$COMPOSE_FILE" logs --since=1h postgres 2>/dev/null | \
        grep -i 'error\|FATAL\|PANIC' | tail -10 || echo "  Ошибок нет"

    echo -e "\n${BLUE}--- Приложения ---${NC}"
    docker ps --filter "label=nji.project" -q 2>/dev/null | while read -r cid; do
        local name
        name=$(docker inspect --format='{{.Name}}' "$cid" | tr -d '/')
        local errors
        errors=$(docker logs --since=1h "$cid" 2>&1 | grep -ci 'error\|ERR\|unhandled' || true)
        if [[ "$errors" -gt 0 ]]; then
            warn "$name: $errors ошибок"
        fi
    done
}

# --- Top ---

cmd_top() {
    header "Ресурсы контейнеров"
    docker stats --no-stream --format "table {{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.MemPerc}}\t{{.NetIO}}\t{{.BlockIO}}"
}

# --- Диск ---

cmd_disk() {
    header "Использование диска"
    df -h / | awk 'NR==1 || NR==2'

    echo ""
    header "Docker disk usage"
    docker system df

    echo ""
    header "Крупнейшие Docker images"
    docker images --format "table {{.Repository}}:{{.Tag}}\t{{.Size}}" | head -15

    echo ""
    header "Volumes"
    docker system df -v 2>/dev/null | grep -A100 "^VOLUME" | head -20
}

# --- SSL ---

cmd_ssl() {
    header "SSL сертификаты"

    # Получить все домены из БД
    local domains
    domains=$(docker compose -f "$COMPOSE_FILE" exec -T postgres \
        psql -U nji -d nji -t -c "SELECT domain FROM domains;" 2>/dev/null | tr -d ' ')

    if [[ -z "$domains" ]]; then
        info "Нет настроенных доменов"
        return
    fi

    while IFS= read -r domain; do
        [[ -z "$domain" ]] && continue
        check_ssl_cert "$domain"
    done <<< "$domains"
}

# --- Очистка ---

cmd_cleanup() {
    local target="${1:-}"

    case "$target" in
        images)
            header "Очистка Docker images"
            docker image prune -af --filter "until=168h"
            ok "Старые images удалены"
            ;;
        logs)
            header "Очистка логов сборки"
            docker compose -f "$COMPOSE_FILE" exec -T postgres \
                psql -U nji -d nji -c "UPDATE deployments SET build_log = '' WHERE created_at < now() - interval '30 days' AND build_log != '';"
            ok "Старые логи сборки очищены"
            ;;
        all)
            cmd_cleanup images
            cmd_cleanup logs
            header "Очистка Docker system"
            docker system prune -f --volumes --filter "label!=nji.keep"
            ok "Полная очистка завершена"
            ;;
        *)
            echo "Использование: health.sh cleanup {images|logs|all}"
            ;;
    esac
}

# --- Точка входа ---

case "${1:-status}" in
    status)    cmd_status ;;
    check)     cmd_check "${2:-all}" "${3:-}" ;;
    diagnose)  cmd_diagnose ;;
    logs)      cmd_logs "${2:-platform}" "${3:-100}" ;;
    errors)    cmd_errors ;;
    top)       cmd_top ;;
    disk)      cmd_disk ;;
    ssl)       cmd_ssl ;;
    cleanup)   cmd_cleanup "${2:-}" ;;
    *)
        echo "Использование: $0 {status|check|diagnose|logs|errors|top|disk|ssl|cleanup}"
        exit 1
        ;;
esac
