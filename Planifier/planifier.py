#!/usr/bin/env python3
import subprocess
import os

def schedule_daily_task(script_path, hour=2, minute=0):
    """
    Ajoute une tâche cron qui s'exécute tous les jours à 2h
    """
    try:
        # Vérifier que le script existe
        if not os.path.exists(script_path):
            print(f"Erreur: Le script {script_path} n'existe pas")
            return False
        
        # Rendre le script exécutable
        os.chmod(script_path, 0o755)
        
        # Créer la ligne cron
        cron_line = f"{minute} {hour} * * * {os.path.abspath(script_path)}"
        
        # Commande pour ajouter à crontab
        cmd = f'(crontab -l 2>/dev/null; echo "{cron_line}") | crontab -'
        
        # Exécuter la commande
        result = subprocess.run(cmd, shell=True, capture_output=True, text=True)
        
        if result.returncode == 0:
            print(f"✅ Tâche planifiée: {cron_line}")
            return True
        else:
            print(f"❌ Erreur: {result.stderr}")
            return False
            
    except Exception as e:
        print(f"Erreur: {e}")
        return False

if __name__ == "__main__":
    script_path = input("Chemin du script à planifier: ").strip()
    schedule_daily_task(script_path)