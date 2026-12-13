#!/bin/sh
# Operate a separate Hermes project. Never source the NAS installer's .env.
set -eu
umask 077
fail() { echo "$*" >&2; exit 1; }
[ "$#" = 2 ] || fail "Usage: $0 INSTALL_DIR prepare|login|check|up|status|down"
root=$(CDPATH='' cd "$(dirname "$0")/.." && pwd)
unset TELEGRAM_BOT_TOKEN TELEGRAM_ALLOWED_USERS
compose() {
    docker compose --env-file /dev/null -p nas-hermes -f "$root/compose.hermes.yaml" "$@"
}
# Stopping must still work after revocation. These commands create no containers.
case "$2" in
    status) NAS_HERMES_TOKEN=inactive compose ps; exit ;;
    down) NAS_HERMES_TOKEN=inactive compose down; exit ;;
esac
dir=$1
envfile=$dir/.env
bot=$dir/hermes.env
[ -f "$envfile" ] && [ ! -L "$envfile" ] && [ ! -L "$bot" ] || fail 'Use the private NAS install directory with regular files.'
field() {
    awk -F= -v k="$1" '$1==k {if (++n>1 || NF!=2) exit 1; print $2}' "$2" || fail "Duplicate or invalid $1"
}
if [ "$2" = prepare ]; then
    if ! grep -Eq '^[[:space:]]*(export[[:space:]]+)?NAS_HERMES_TOKEN[[:space:]]*=' "$envfile"; then
        token=$(openssl rand -hex 32)
        printf '\nNAS_HERMES_TOKEN=%s\n' "$token" >> "$envfile"
    fi
    if [ ! -e "$bot" ]; then
        (set -C; printf 'TELEGRAM_ALLOWED_USERS=\nTELEGRAM_BOT_TOKEN=\n' > "$bot")
    fi
fi
NAS_HERMES_TOKEN=$(field NAS_HERMES_TOKEN "$envfile")
printf '%s\n' "$NAS_HERMES_TOKEN" | grep -Eq '^[0-9a-f]{64}$' || fail 'Run prepare and use a dedicated 64-character lowercase hex token.'
# Refuse accidental reuse even when the owner credential is quoted. Never
# pass that credential to Compose or load it as shell code.
awk -F= '
    /^NAS_HERMES_TOKEN=/ { token=$2 }
    /^NAS_TOKEN=/ { owner=$0 }
    END { if (owner == "" || index(owner,token) || index(owner,"$")) exit 1 }
' "$envfile" || fail 'Use a dedicated Hermes credential and a literal NAS owner token.'
[ -f "$bot" ] || fail 'Run prepare first.'
export NAS_HERMES_TOKEN
case "$2" in
    prepare)
        echo 'Prepared a private credential. Apply the NAS service upgrade before login. Fill in hermes.env before starting Telegram.'
        ;;
    login)
        compose run --rm -T --entrypoint /bin/sh gateway -ec '
            umask 077
            mkdir -p /opt/data/run
            if [ ! -e /opt/data/config.yaml ]; then
                cat > /opt/data/config.tmp
                mv /opt/data/config.tmp /opt/data/config.yaml
            fi' < "$root/hermes/config.yaml"
        compose run --rm gateway auth add openai-codex --type oauth
        ;;
    check) compose run --rm gateway mcp test nas ;;
    up)
        TELEGRAM_ALLOWED_USERS=$(field TELEGRAM_ALLOWED_USERS "$bot")
        TELEGRAM_BOT_TOKEN=$(field TELEGRAM_BOT_TOKEN "$bot")
        printf '%s\n' "$TELEGRAM_ALLOWED_USERS" | grep -Eq '^[1-9][0-9]{0,18}$' || fail 'Set one numeric Telegram user ID in hermes.env.'
        printf '%s\n' "$TELEGRAM_BOT_TOKEN" | grep -Eq '^[0-9]+:[A-Za-z0-9_-]{20,}$' || fail 'Set a Telegram bot token in hermes.env.'
        export TELEGRAM_BOT_TOKEN TELEGRAM_ALLOWED_USERS
        compose run --rm -T --entrypoint /bin/sh gateway -ec '
            test -s /opt/data/config.yaml && test -s /opt/data/auth.json
        ' || fail 'Run login before starting the gateway.'
        compose up -d
        ;;
    *) fail 'Unknown command' ;;
esac
