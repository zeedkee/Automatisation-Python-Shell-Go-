package main

import (
    "fmt"
    "os"
    "path/filepath"
    "sort"
)

type FileInfo struct {
    Path string
    Size int64
}

func getLargestFiles(directory string, topN int) ([]FileInfo, error) {
    var files []FileInfo

    err := filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
        if err != nil {
            return nil // Ignorer les erreurs et continuer
        }

        if !info.IsDir() {
            files = append(files, FileInfo{
                Path: path,
                Size: info.Size(),
            })
        }

        return nil
    })

    if err != nil {
        return nil, err
    }

    // Trier par taille décroissante
    sort.Slice(files, func(i, j int) bool {
        return files[i].Size > files[j].Size
    })

    // Retourner les N premiers
    if len(files) > topN {
        return files[:topN], nil
    }
    return files, nil
}

func formatSize(size int64) string {
    const unit = 1024
    if size < unit {
        return fmt.Sprintf("%d B", size)
    }
    div, exp := int64(unit), 0
    for n := size / unit; n >= unit; n /= unit {
        div *= unit
        exp++
    }
    return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}

func main() {
    directory := "."
    topN := 5

    fmt.Printf("Les %d plus gros fichiers dans %s:\n", topN, directory)
    fmt.Println("------------------------------------------------------------")

    files, err := getLargestFiles(directory, topN)
    if err != nil {
        fmt.Printf("Erreur: %v\n", err)
        return
    }

    for i, file := range files {
        fmt.Printf("%2d. %10s - %s\n", i+1, formatSize(file.Size), file.Path)
    }
}