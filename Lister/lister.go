package main

import (
    "bufio"
    "fmt"
    "os"
    "os/exec"
    "strings"
)

func listConnectedUsers() {
    fmt.Println("Utilisateurs actuellement connectés:")
    fmt.Println(strings.Repeat("-", 50))

    // Exécuter la commande 'who'
    cmd := exec.Command("who")
    output, err := cmd.Output()
    if err != nil {
        fmt.Printf("Erreur: %v\n", err)
        return
    }

    // Afficher le résultat
    if len(output) > 0 {
        fmt.Print(string(output))
    } else {
        fmt.Println("Aucun utilisateur connecté")
    }
}

func main() {
    listConnectedUsers()
}