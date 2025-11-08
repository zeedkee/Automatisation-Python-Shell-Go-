package main

import (
    "fmt"
    "os"
    "os/exec"
    "strings"
)

func restartService(serviceName string) error {
    fmt.Printf("Redémarrage du service %s...\n", serviceName)

    // Vérifier si le service existe et est actif
    cmd := exec.Command("systemctl", "is-active", serviceName)
    if err := cmd.Run(); err != nil {
        return fmt.Errorf("le service %s n'est pas actif ou n'existe pas", serviceName)
    }

    // Redémarrer le service avec sudo
    cmd = exec.Command("sudo", "systemctl", "restart", serviceName)
    output, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("erreur redémarrage: %v - %s", err, strings.TrimSpace(string(output)))
    }

    fmt.Printf("✅ Service %s redémarré avec succès\n", serviceName)
    
    // Afficher le statut
    cmd = exec.Command("systemctl", "status", serviceName, "--no-pager")
    statusOutput, _ := cmd.CombinedOutput()
    fmt.Println(string(statusOutput))

    return nil
}

func main() {
    serviceName := "nginx"
    if len(os.Args) > 1 {
        serviceName = os.Args[1]
    }

    if err := restartService(serviceName); err != nil {
        fmt.Printf("❌ %v\n", err)
        os.Exit(1)
    }
}