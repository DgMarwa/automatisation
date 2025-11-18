#!/bin/bash
SOURCE_DIR="/etc"
DEST_DIR="/tmp"
DATE=$(date +%F)
ZIP_FILE="$DEST_DIR/backup-$DATE.zip"

echo "Création de l'archive $ZIP_FILE..."
zip -r "$ZIP_FILE" "$SOURCE_DIR"

echo "Archive créée avec succès : $ZIP_FILE"