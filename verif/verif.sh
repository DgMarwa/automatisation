#!/usr/bin/env bash
# check200.sh
set -euo pipefail

URL="${1:-}"
TIMEOUT="${2:-8}"

if [[ -z "$URL" ]]; then
  echo "Usage: $0 <url> [timeout_seconds]" >&2
  exit 2
fi

# Ajoute https:// si absent
if [[ "$URL" != http://* && "$URL" != https://* ]]; then
  URL="https://$URL"
fi

# -I = HEAD, -L = suivre redirections, -k désactivé (on garde vérif TLS)
# --max-time définit le timeout global
STATUS=$(curl -I -sS -L --max-time "$TIMEOUT" -o /dev/null -w "%{http_code}" "$URL" || true)

# Si serveur n'aime pas HEAD (par ex. 405), on tente GET
if [[ "$STATUS" == "405" || "$STATUS" == "000" ]]; then
  STATUS=$(curl -sS -L --max-time "$TIMEOUT" -o /dev/null -w "%{http_code}" "$URL" || true)
fi

if [[ "$STATUS" == "200" ]]; then
  echo "✅ Accessible (HTTP $STATUS)"
else
  echo "❌ Non accessible (HTTP $STATUS)"
  exit 1
fi