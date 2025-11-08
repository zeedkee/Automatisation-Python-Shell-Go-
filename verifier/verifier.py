import requests

def check_website(url="https://example.com"):
    """
    Vérifie si un site web est accessible
    """
    try:
        response = requests.get(url, timeout=10)
        
        if response.status_code == 200:
            print(f"✅ Le site {url} est accessible (HTTP {response.status_code})")
            return True
        else:
            print(f"❌ Le site {url} retourne un code HTTP {response.status_code}")
            return False
            
    except requests.exceptions.RequestException as e:
        print(f"❌ Erreur de connexion à {url}: {e}")
        return False

if __name__ == "__main__":
    check_website()