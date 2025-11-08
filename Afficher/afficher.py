import os
import humanize

def get_largest_files(directory=".", top_n=5):
    """
    Affiche les N plus gros fichiers d'un dossier
    """
    try:
        files = []
        
        # Parcourir récursivement le dossier
        for root, dirs, filenames in os.walk(directory):
            for filename in filenames:
                filepath = os.path.join(root, filename)
                
                try:
                    size = os.path.getsize(filepath)
                    files.append((filepath, size))
                except (OSError, IOError):
                    continue  # Ignorer les fichiers inaccessibles
        
        # Trier par taille (décroissant) et prendre les N premiers
        files.sort(key=lambda x: x[1], reverse=True)
        top_files = files[:top_n]
        
        print(f"Les {top_n} plus gros fichiers dans {directory}:")
        print("-" * 80)
        
        for i, (filepath, size) in enumerate(top_files, 1):
            human_size = humanize.naturalsize(size)
            print(f"{i:2d}. {human_size:>10} - {filepath}")
            
    except Exception as e:
        print(f"Erreur: {e}")

if __name__ == "__main__":
    get_largest_files()