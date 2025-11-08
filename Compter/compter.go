package main

import (
    "fmt"
    "os"
    "os/exec"
    "os/user"
    "strings"
)

func countUserProcesses(username string) (int, error) {
    // Si aucun username n'est spécifié, utiliser l'utilisateur courant
    if username == "" {
        currentUser, err := user.Current()
        if err != nil {
            return 0, fmt.Errorf("erreur obtention utilisateur courant: %v", err)
        }
        username = currentUser.Username
    }

    // Exécuter ps -u username -o pid=
    cmd := exec.Command("ps", "-u", username, "-o", "pid=")
    output, err := cmd.Output()
    if err != nil {
        return 0, fmt.Errorf("erreur exécution commande ps: %v", err)
    }

    // Compter les lignes non vides
    lines := strings.Split(strings.TrimSpace(string(output)), "\n")
    count := 0
    for _, line := range lines {
        if strings.TrimSpace(line) != "" {
            count++
        }
    }

    return count, nil
}

func main() {
    var username string
    if len(os.Args) > 1 {
        username = os.Args[1]
    }

    count, err := countUserProcesses(username)
    if err != nil {
        fmt.Printf("❌ Erreur: %v\n", err)
        os.Exit(1)
    }

    if username == "" {
        currentUser, _ := user.Current()
        username = currentUser.Username
    }

    fmt.Printf("👤 Utilisateur: %s\n", username)
    fmt.Printf("📊 Nombre de processus: %d\n", count)

    // Afficher les 5 premiers processus
    fmt.Println("\n5 premiers processus:")
    cmd := exec.Command("ps", "-u", username, "-o", "pid,comm", "--no-headers")
    output, _ := cmd.Output()
    lines := strings.Split(string(output), "\n")
    for i := 0; i < 5 && i < len(lines); i++ {
        if lines[i] != "" {
            fmt.Println(lines[i])
        }
    }
}