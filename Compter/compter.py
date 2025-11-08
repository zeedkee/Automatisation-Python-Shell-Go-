import subprocess
import getpass

def count_user_processes(username=None):
    """
    Compte le nombre de processus pour un utilisateur
    """
    try:
        # Si aucun username n'est spécifié, utiliser l'utilisateur courant
        if username is None:
            username = getpass.getuser()
        
        # Compter les processus avec ps
        cmd = ["ps", "-u", username, "-o", "pid="]
        result = subprocess.run(cmd, capture_output=True, text=True)
        
        if result.returncode == 0:
            # Compter le nombre de lignes (processus)
            processes = result.stdout.strip().split('\n')
            count = len([p for p in processes if p.strip()])
            
            print(f"👤 Utilisateur: {username}")
            print(f"📊 Nombre de processus: {count}")
            return count
        else:
            print(f"Erreur lors du comptage des processus")
            return -1
            
    except Exception as e:
        print(f"Erreur: {e}")
        return -1

if __name__ == "__main__":
    import sys
    username = sys.argv[1] if len(sys.argv) > 1 else None
    count_user_processes(username)