#!/usr/bin/env python3
import smtplib
from email.mime.text import MimeText
from email.mime.multipart import MimeMultipart
import os

def send_alert_email(subject, message, to_email, smtp_server="localhost", smtp_port=25):
    """
    Envoie un email d'alerte
    """
    try:
        # Créer le message
        msg = MimeMultipart()
        msg['From'] = "alert@system.com"
        msg['To'] = to_email
        msg['Subject'] = subject
        
        # Ajouter le corps du message
        msg.attach(MimeText(message, 'plain'))
        
        # Envoyer l'email
        with smtplib.SMTP(smtp_server, smtp_port) as server:
            # server.login("username", "password")  # Décommenter si authentification nécessaire
            text = msg.as_string()
            server.sendmail(msg['From'], msg['To'], text)
            
        print(f"✅ Email d'alerte envoyé à {to_email}")
        return True
        
    except Exception as e:
        print(f"❌ Erreur lors de l'envoi de l'email: {e}")
        return False

if __name__ == "__main__":
    subject = "Alerte Système"
    message = "Une alerte système a été déclenchée. Veuillez vérifier."
    to_email = "admin@example.com"
    
    send_alert_email(subject, message, to_email)