SOURCE_DIR="/etc"
BACKUP_FILE="/tmp/backup.zip"

echo "Création du backup de $SOURCE_DIR vers $BACKUP_FILE"

# Créer l'archive ZIP
if zip -r "$BACKUP_FILE" "$SOURCE_DIR" > /dev/null 2>&1; then
    echo "Backup créé avec succès!"
    echo "Taille: $(du -h "$BACKUP_FILE" | cut -f1)"
else
    echo "Erreur lors de la création du backup"
    exit 1
fi