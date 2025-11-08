TO_EMAIL="admin@example.com"
SUBJECT="Alerte Système"
MESSAGE="Une alerte système a été déclenchée. Veuillez vérifier."

echo "Envoi d'email d'alerte à $TO_EMAIL..."

# Utiliser la commande mail
echo "$MESSAGE" | mail -s "$SUBJECT" "$TO_EMAIL"

# Alternative avec sendmail
# echo "Subject: $SUBJECT" > /tmp/email.txt
# echo "" >> /tmp/email.txt
# echo "$MESSAGE" >> /tmp/email.txt
# sendmail "$TO_EMAIL" < /tmp/email.txt

if [ $? -eq 0 ]; then
    echo "✅ Email d'alerte envoyé avec succès"
else
    echo "❌ Erreur lors de l'envoi de l'email"
    exit 1
fi