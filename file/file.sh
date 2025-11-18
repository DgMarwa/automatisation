#!/usr/bin/env bash
# top_files.sh
set -euo pipefail

echo "📦 5 plus gros fichiers dans le dossier courant :"
find . -type f -exec du -b {} + 2>/dev/null | sort -nr | head -n 5 | while read -r size file; do
  human=$(numfmt --to=iec --suffix=B "$size")
  echo " - $file ($human)"
done