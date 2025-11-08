SERVICE_NAME="${1:-nginx}"

echo "Redémarrage du service $SERVICE_NAME..."

# Vérifier si le service existe
if ! systemctl is-active "$SERVICE_NAME" > /dev/null 2>&1; then
    echo "Le service $SERVICE_NAME n'est pas actif ou n'existe pas"
    exit 1
fi

# Redémarrer le service
if sudo systemctl restart "$SERVICE_NAME"; then
    echo "✅ Service $SERVICE_NAME redémarré avec succès"
    
    # Vérifier le statut
    systemctl status "$SERVICE_NAME" --no-pager
else
    echo "❌ Erreur lors du redémarrage du service $SERVICE_NAME"
    exit 1
fi