#!/usr/bin/env bash
# ReX-API liveness watchdog.
#
# The gateway has twice gone silent while the container still reported "Up":
# the process answered nothing, the accept backlog filled, and the site stayed
# down for hours until someone restarted it by hand. A container health check
# alone does not catch this because the process is alive -- it just never
# answers.
#
# This script probes the local API, and restarts the container when it fails
# repeatedly. It writes a breadcrumb before every restart so the cause can still
# be investigated afterwards (the goroutine dump from the hung process is the
# evidence that matters, so it is captured first).

set -uo pipefail

CONTAINER="${REX_CONTAINER:-ReX-API}"
PROBE_URL="${REX_PROBE_URL:-http://127.0.0.1:3000/api/status}"
PROBE_TIMEOUT="${REX_PROBE_TIMEOUT:-8}"
FAIL_THRESHOLD="${REX_FAIL_THRESHOLD:-3}"
STATE_DIR="${REX_STATE_DIR:-/var/lib/rex-watchdog}"
LOG_FILE="$STATE_DIR/watchdog.log"
FAIL_FILE="$STATE_DIR/failures"
DUMP_DIR="$STATE_DIR/dumps"

mkdir -p "$DUMP_DIR"
touch "$LOG_FILE" "$FAIL_FILE"

log() {
    printf '%s %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*" >>"$LOG_FILE"
}

# Only the tail matters; the log would otherwise grow without bound on a box
# that runs for months.
trim_log() {
    if [ -f "$LOG_FILE" ] && [ "$(wc -l <"$LOG_FILE")" -gt 2000 ]; then
        tail -n 1000 "$LOG_FILE" >"$LOG_FILE.tmp" && mv "$LOG_FILE.tmp" "$LOG_FILE"
    fi
}

probe() {
    curl -fsS -o /dev/null --max-time "$PROBE_TIMEOUT" "$PROBE_URL" 2>/dev/null
}

# Capture the goroutine dump of the hung process before killing it. Without this
# the only evidence is "it stopped answering", which is what made the previous
# two incidents so hard to diagnose.
capture_dump() {
    local pid dump
    pid="$(docker inspect -f '{{.State.Pid}}' "$CONTAINER" 2>/dev/null || true)"
    if [ -z "$pid" ] || [ "$pid" = "0" ]; then
        log "no running pid for $CONTAINER, skipping dump"
        return
    fi
    dump="$DUMP_DIR/$(date '+%Y%m%d-%H%M%S').dump"
    log "capturing goroutine dump to $dump"
    kill -QUIT "$pid" 2>/dev/null || true
    sleep 3
    docker logs --since 10s "$CONTAINER" >"$dump" 2>&1 || true
    log "dump captured: $(wc -l <"$dump") lines"
}

if probe; then
    if [ -s "$FAIL_FILE" ] && [ "$(cat "$FAIL_FILE")" != "0" ]; then
        log "recovered after $(cat "$FAIL_FILE") failed probe(s)"
    fi
    echo 0 >"$FAIL_FILE"
    exit 0
fi

failures=$(( $(cat "$FAIL_FILE" 2>/dev/null || echo 0) + 1 ))
# Guard the counter: a corrupted state file must not overflow the comparison and
# silently disable the restart.
case "$failures" in
    ''|*[!0-9]*) failures=1 ;;
esac
echo "$failures" >"$FAIL_FILE"
log "probe failed ($failures/$FAIL_THRESHOLD): $PROBE_URL"

if [ "$failures" -lt "$FAIL_THRESHOLD" ]; then
    exit 1
fi

capture_dump
log "restarting $CONTAINER after $failures consecutive failures"
if docker restart "$CONTAINER" >>"$LOG_FILE" 2>&1; then
    log "restart issued"
else
    log "restart FAILED"
fi
echo 0 >"$FAIL_FILE"
trim_log
exit 0
