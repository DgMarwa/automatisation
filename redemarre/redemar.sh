#!/usr/bin/env bash
# restart_service.sh
set -euo pipefail

SERVICE="${1:-}"
if [[ -z "$SERVICE" ]]; then
  echo "Usage: $0 <nom_du_service>" >&2
  exit 2
fi

echo "🔄 Tentative de redémarrage du service '$SERVICE'..."
if sudo systemctl restart "$SERVICE"; then
  echo "✅ Service '$SERVICE' redémarré avec succès."
else
  echo "❌ Échec du redémarrage du service '$SERVICE'."
  exit 1
fi