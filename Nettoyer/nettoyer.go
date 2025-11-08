package main

import (
    "fmt"
    "os"
    "path/filepath"
    "time"
)

func cleanOldLogs(logDir string, days int) error {
    //  date limite
    cutoffTime := time.Now().AddDate(0, 0, -days)
    
    // contenu du dossier
    files, err := os.ReadDir(logDir)
    if err != nil {
        return fmt.Errorf("erreur lecture dossier: %v", err)
    }
    
    for _, file := range files {
        if !file.IsDir() {
            filePath := filepath.Join(logDir, file.Name())
            
            // Obtenir les informations du fichier
            info, err := os.Stat(filePath)
            if err != nil {
                continue
            }
            
            // Vérification
            if info.ModTime().Before(cutoffTime) {
                err := os.Remove(filePath)
                if err != nil {
                    fmt.Printf("Erreur suppression %s: %v\n", file.Name(), err)
                } else {
                    fmt.Printf("Supprimé: %s\n", file.Name())
                }
            }
        }
    }
    return nil
}

func main() {
    logDir := "/var/log/myapp"
    days := 7
    
    fmt.Printf("Nettoyage des logs de plus de %d jours dans %s\n", days, logDir)
    
    if err := cleanOldLogs(logDir, days); err != nil {
        fmt.Printf("Erreur: %v\n", err)
    } else {
        fmt.Println("Nettoyage terminé!")
    }
}