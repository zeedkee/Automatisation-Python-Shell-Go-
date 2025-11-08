package main

import (
    "fmt"
    "syscall"
)

func checkDiskUsage(threshold float64) bool {
    var stat syscall.Statfs_t

    err := syscall.Statfs("/", &stat)
    if err != nil {
        fmt.Printf("Erreur: %v\n", err)
        return false
    }

    // Calculer les tailles
    total := stat.Blocks * uint64(stat.Bsize)
    free := stat.Bfree * uint64(stat.Bsize)
    used := total - free

    // Calculer le pourcentage libre
    freePercent := (float64(free) / float64(total)) * 100

    fmt.Printf("Espace disque - Total: %d Go, Utilisé: %d Go, Libre: %d Go (%.1f%%)\n",
        total/(1024*1024*1024), used/(1024*1024*1024), free/(1024*1024*1024), freePercent)

    if freePercent < threshold {
        fmt.Printf("🚨 ALERTE: Espace disque libre inférieur à %.0f%%!\n", threshold)
        return false
    } else {
        fmt.Println("✅ Espace disque suffisant")
        return true
    }
}

func main() {
    checkDiskUsage(10)
}