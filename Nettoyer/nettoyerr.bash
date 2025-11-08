

LOG_DIR="/var/log/myapp"
DAYS=7

echo "Nettoyage des logs de plus de $DAYS jours dans $LOG_DIR"

# Utiliser find pour trouver et supprimer les fichiers anciens
find "$LOG_DIR" -type f -name "*.log" -mtime +$DAYS -delete

echo "Nettoyage terminé!"