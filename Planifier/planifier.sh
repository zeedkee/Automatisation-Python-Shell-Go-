#!/bin/bash

# Planifier une tâche cron
SCRIPT_PATH="$1"
HOUR=2
MINUTE=0

if [ -z "$SCRIPT_PATH" ]; then
    echo "Usage: $0 <chemin_du_script>"
    exit 1
fi

if [ ! -f "$SCRIPT_PATH" ]; then
    echo "Erreur: Le script $SCRIPT_PATH n'existe pas"
    exit 1
fi

# Rendre le script exécutable
chmod +x "$SCRIPT_PATH"

# Créer la ligne cron
CRON_LINE="$MINUTE $HOUR * * * $(realpath "$SCRIPT_PATH")"

echo "Ajout de la tâche cron: $CRON_LINE"

# Ajouter à crontab
(crontab -l 2>/dev/null; echo "$CRON_LINE") | crontab -

if [ $? -eq 0 ]; then
    echo "✅ Tâche planifiée avec succès"
    
    # Afficher le crontab actuel
    echo ""
    echo "Crontab actuel:"
    crontab -l
else
    echo "❌ Erreur lors de l'ajout de la tâche cron"
    exit 1
fi