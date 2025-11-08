import shutil

def check_disk_usage(threshold=10):
    """
    Vérifie l'espace disque libre et alerte si < seuil
    """
    try:
        # Obtenir les statistiques du disque
        total, used, free = shutil.disk_usage("/")
        
        # Calculer le pourcentage libre
        free_percent = (free / total) * 100
        
        print(f"Espace disque - Total: {total // (2**30)} Go, "
              f"Utilisé: {used // (2**30)} Go, "
              f"Libre: {free // (2**30)} Go ({free_percent:.1f}%)")
        
        if free_percent < threshold:
            print(f"🚨 ALERTE: Espace disque libre inférieur à {threshold}%!")
            return False
        else:
            print("✅ Espace disque suffisant")
            return True
            
    except Exception as e:
        print(f"Erreur lors de la vérification du disque: {e}")
        return False

if __name__ == "__main__":
    check_disk_usage()