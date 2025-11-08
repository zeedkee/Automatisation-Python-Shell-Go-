
import os
import time
from datetime import datetime, timedelta

def clean_old_logs(log_dir="/var/log/myapp", days=7):
    """
    Supprime les fichiers logs plus anciens que 7 jours
    """
    try:
        # date limite
        cutoff_time = time.time() - (days * 24 * 60 * 60)
        
        # Parcourir 
        for filename in os.listdir(log_dir):
            filepath = os.path.join(log_dir, filename)
            
            # Vérification
            if os.path.isfile(filepath):
                file_mtime = os.path.getmtime(filepath)
                
                if file_mtime < cutoff_time:
                    os.remove(filepath)
                    print(f"Supprimé: {filename}")
                    
        print("Nettoyage terminé!")
        
    except Exception as e:
        print(f"Erreur: {e}")

if __name__ == "__main__":
    clean_old_logs()
