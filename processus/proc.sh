#!/usr/bin/env bash
# count_processes.sh
set -euo pipefail

USER="${1:-}"
if [[ -z "$USER" ]]; then
  echo "Usage: $0 <nom_utilisateur>" >&2
  exit 2
fi

if ! id "$USER" &>/dev/null; then
  echo "❌ Utilisateur '$USER' introuvable." >&2
  exit 1
fi

COUNT=$(ps -u "$USER" -o pid= | wc -l)
echo "👤 Utilisateur '$USER' a $COUNT processus en cours."
