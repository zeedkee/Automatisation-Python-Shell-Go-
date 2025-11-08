URL="https://example.com"

echo "Vérification de la disponibilité de $URL"

# Utiliser curl pour vérifier le statut HTTP
HTTP_STATUS=$(curl -s -o /dev/null -w "%{http_code}" "$URL")

if [ "$HTTP_STATUS" -eq 200 ]; then
    echo "✅ Le site $URL est accessible (HTTP $HTTP_STATUS)"
else
    echo "❌ Le site $URL retourne un code HTTP $HTTP_STATUS"
fi