#!/usr/bin/env bash
# add_cron_daily.sh
set -euo pipefail

SCRIPT_PATH="${1:-/opt/scripts/mon_script.sh}"
LOG_PATH="${2:-/var/log/mon_script.log}"
CRON_ID="${3:-DAILY_SCRIPT_EXAMPLE}"

CRON_LINE="0 2 * * * /usr/bin/env bash ${SCRIPT_PATH} >> ${LOG_PATH} 2>&1 # CRON_ID=${CRON_ID}"

# Récupère la crontab courante (ou vide) et enlève les anciennes entrées avec le même CRON_ID
( crontab -l 2>/dev/null | grep -v "CRON_ID=${CRON_ID}" ; echo "${CRON_LINE}" ) | crontab -

echo "✅ Tâche planifiée ajoutée/actualisée : ${CRON_LINE}"