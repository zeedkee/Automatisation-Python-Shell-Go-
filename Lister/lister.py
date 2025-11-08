import subprocess
import getpass

def list_connected_users():
    """
    Affiche la liste des utilisateurs connectés
    """
    try:
        # Exécuter la commande 'who'
        result = subprocess.run(['who'], capture_output=True, text=True)
        
        if result.returncode == 0:
            users = result.stdout.strip().split('\n')
            
            if users and users[0]:  # Vérifier si la liste n'est pas vide
                print("Utilisateurs actuellement connectés:")
                print("-" * 50)
                for user in users:
                    print(user)
            else:
                print("Aucun utilisateur connecté")
        else:
            print("Erreur lors de l'exécution de la commande 'who'")
            
    except Exception as e:
        print(f"Erreur: {e}")

if __name__ == "__main__":
    list_connected_users()