import subprocess
import sys

def restart_service(service_name="nginx"):
    """
    Redémarre un service système
    """
    try:
        print(f"Redémarrage du service {service_name}...")
        
        # Vérifier si le service existe
        result = subprocess.run(
            ["systemctl", "is-active", service_name],
            capture_output=True,
            text=True
        )
        
        if result.returncode != 0:
            print(f"Le service {service_name} n'est pas actif ou n'existe pas")
            return False
        
        # Redémarrer le service
        result = subprocess.run(
            ["sudo", "systemctl", "restart", service_name],
            capture_output=True,
            text=True
        )
        
        if result.returncode == 0:
            print(f"✅ Service {service_name} redémarré avec succès")
            return True
        else:
            print(f"❌ Erreur lors du redémarrage: {result.stderr}")
            return False
            
    except Exception as e:
        print(f"Erreur: {e}")
        return False

if __name__ == "__main__":
    service = sys.argv[1] if len(sys.argv) > 1 else "nginx"
    restart_service(service)