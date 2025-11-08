import zipfile
import os
from datetime import datetime

def create_backup(source_dir="/etc", backup_path="/tmp/backup.zip"):
    """
    Crée une archive ZIP d'un dossier
    """
    try:
        with zipfile.ZipFile(backup_path, 'w', zipfile.ZIP_DEFLATED) as zipf:
            # Parcourir récursivement le dossier
            for root, dirs, files in os.walk(source_dir):
                for file in files:
                    file_path = os.path.join(root, file)
                    # Créer le chemin relatif dans l'archive
                    arcname = os.path.relpath(file_path, source_dir)
                    zipf.write(file_path, arcname)
                    
        print(f"Backup créé: {backup_path}")
        print(f"Taille: {os.path.getsize(backup_path)} octets")
        
    except Exception as e:
        print(f"Erreur lors de la création du backup: {e}")

if __name__ == "__main__":
    create_backup()