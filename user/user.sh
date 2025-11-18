#!/usr/bin/env bash
# list_users.sh
set -euo pipefail

echo "👥 Utilisateurs connectés :"
who | awk '{print $1}' | sort | uniq | while read -r user; do
  echo " - $user"
