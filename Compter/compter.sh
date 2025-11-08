USERNAME="${1:-$USER}"

echo "Comptage des processus pour l'utilisateur: $USERNAME"

# Méthode 1: avec ps
COUNT=$(ps -u "$USERNAME" -o pid= | wc -l)


echo "👤 Utilisateur: $USERNAME"
echo "📊 Nombre de processus: $COUNT"


echo ""
echo "5 premiers processus:"
ps -u "$USERNAME" -o pid,comm --no-headers | head -n 5