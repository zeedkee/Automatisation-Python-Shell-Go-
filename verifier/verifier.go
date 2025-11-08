package main

import (
    "fmt"
    "net/http"
    "time"
)

func checkWebsite(url string) bool {
    client := &http.Client{
        Timeout: 10 * time.Second,
    }

    resp, err := client.Get(url)
    if err != nil {
        fmt.Printf("❌ Erreur de connexion à %s: %v\n", url, err)
        return false
    }
    defer resp.Body.Close()

    if resp.StatusCode == 200 {
        fmt.Printf("✅ Le site %s est accessible (HTTP %d)\n", url, resp.StatusCode)
        return true
    } else {
        fmt.Printf("❌ Le site %s retourne un code HTTP %d\n", url, resp.StatusCode)
        return false
    }
}

func main() {
    url := "https://example.com"
    checkWebsite(url)
}