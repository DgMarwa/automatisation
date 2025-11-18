#!/usr/bin/env bash
# send_alert_mailx.sh
set -euo pipefail

TO="${1:-}"
SUBJECT="${2:-}"
MESSAGE="${3:-}"

if [[ -z "$TO" || -z "$SUBJECT" || -z "$MESSAGE" ]]; then
  echo "Usage: $0 <to> <subject> <message>" >&2
  exit 2
fi

# Si mailx est configuré (smtp, auth, tls), c'est direct :
# Exemple de config (~/.mailrc ou /etc/mail.rc):
# set smtp=smtp://smtp.office365.com:587
# set smtp-use-starttls
# set smtp-auth=login
# set smtp-auth-user=vous@domaine.tld
# set smtp-auth-password=***secret***
# set from=vous@domaine.tld

printf "%s\n" "$MESSAGE" | mailx -s "$SUBJECT" "$TO"
echo "✅ Alerte envoyée à $TO"