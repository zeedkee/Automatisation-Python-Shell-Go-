package main

import (
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
)

func scheduleCronTask(scriptPath string, hour, minute int) error {
    // Vérifier que le script existe
    if _, err := os.Stat(scriptPath); os.IsNotExist(err) {
        return fmt.Errorf("le script %s n'existe pas", scriptPath)
    }

    // Rendre le script exécutable
    if err := os.Chmod(scriptPath, 0755); err != nil {
        return fmt.Errorf("erreur chmod: %v", err)
    }

    // Obtenir le chemin absolu
    absPath, err := filepath.Abs(scriptPath)
    if err != nil {
        return fmt.Errorf("erreur chemin absolu: %v", err)
    }

    // Créer la ligne cron
    cronLine := fmt.Sprintf("%d %d * * * %s", minute, hour, absPath)

    // Lire le crontab actuel
    cmd := exec.Command("crontab", "-l")
    output, err := cmd.Output()
    currentCron := string(output)

    var newCron strings.Builder
    newCron.WriteString(currentCron)
    
    // Ajouter la nouvelle ligne si elle n'existe pas déjà
    if !strings.Contains(currentCron, cronLine) {
        if currentCron != "" && !strings.HasSuffix(currentCron, "\n") {
            newCron.WriteString("\n")
        }
        newCron.WriteString(cronLine)
        newCron.WriteString("\n")
    }

    // Écrire le nouveau crontab
    cmd = exec.Command("crontab", "-")
    cmd.Stdin = strings.NewReader(newCron.String())
    output, err = cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("erreur crontab: %v - %s", err, output)
    }

    return nil
}

func main() {
    if len(os.Args) < 2 {
        fmt.Println("Usage: go run main.go <chemin_du_script>")
        os.Exit(1)
    }

    scriptPath := os.Args[1]
    hour := 2
    minute := 0

    fmt.Printf("Planification du script %s à exécuter tous les jours à %02d:%02d\n", 
        scriptPath, hour, minute)

    if err := scheduleCronTask(scriptPath, hour, minute); err != nil {
        fmt.Printf("❌ Erreur: %v\n", err)
        os.Exit(1)
    } else {
        fmt.Println("✅ Tâche planifiée avec succès")
    }
}