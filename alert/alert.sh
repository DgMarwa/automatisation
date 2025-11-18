#!/usr/bin/env bash
# disk_check.sh
set -euo pipefail

PATH_TO_CHECK="${1:-/}"
THRESHOLD="${2:-10}"

# On force la sortie en "portable" (-P), en 1K blocs (-k) pour la cohérence
# awk lit la 2e ligne (après l'en-tête)
# % libre = 100 - % utilisé
read -r FS TOTAL USED AVAIL USEP MOUNT <<< "$(df -P -k "$PATH_TO_CHECK" | awk 'NR==2 {print $1, $2, $3, $4, $5, $6}')"

# Retire le '%' de USEP
USEP_NUM="${USEP%%%}"
FREE_PCT=$((100 - USEP_NUM))

if (( FREE_PCT < THRESHOLD )); then
  echo "🚨 Alerte: espace libre ${FREE_PCT}% < ${THRESHOLD}% sur ${MOUNT} (FS=${FS})"
  exit 1
else
  echo "✅ OK: espace libre ${FREE_PCT}% ≥ ${THRESHOLD}% sur ${MOUNT} (FS=${FS})"
fi