THRESHOLD=10

echo "Vérification de l'espace disque..."

# Obtenir le pourcentage d'utilisation du disque
USAGE=$(df / | awk 'NR==2 {print $5}' | sed 's/%//')

# Calculer le pourcentage libre
FREE_PERCENT=$((100 - USAGE))

echo "Espace disque libre: ${FREE_PERCENT}%"

if [ "$FREE_PERCENT" -lt "$THRESHOLD" ]; then
    echo "🚨 ALERTE: Espace disque libre inférieur à ${THRESHOLD}%!"
    exit 1
else
    echo "✅ Espace disque suffisant"
    exit 0
fi