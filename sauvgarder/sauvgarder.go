package main

import (
    "archive/zip"
    "fmt"
    "io"
    "os"
    "path/filepath"
)

func createBackup(sourceDir, backupPath string) error {
    // Créer le fichier ZIP
    zipFile, err := os.Create(backupPath)
    if err != nil {
        return err
    }
    defer zipFile.Close()

    // Créer le writer ZIP
    zipWriter := zip.NewWriter(zipFile)
    defer zipWriter.Close()

    // Fonction pour ajouter les fichiers récursivement
    err = filepath.Walk(sourceDir, func(filePath string, info os.FileInfo, err error) error {
        if err != nil {
            return err
        }

        // Créer l'en-tête du fichier dans l'archive
        header, err := zip.FileInfoHeader(info)
        if err != nil {
            return err
        }

        // Définir le nom relatif dans l'archive
        relPath, err := filepath.Rel(sourceDir, filePath)
        if err != nil {
            return err
        }
        header.Name = relPath

        // Si c'est un dossier, ajouter un slash
        if info.IsDir() {
            header.Name += "/"
        } else {
            header.Method = zip.Deflate
        }

        // Créer l'entrée dans l'archive
        writer, err := zipWriter.CreateHeader(header)
        if err != nil {
            return err
        }

        // Si c'est un fichier, copier son contenu
        if !info.IsDir() {
            file, err := os.Open(filePath)
            if err != nil {
                return err
            }
            defer file.Close()

            _, err = io.Copy(writer, file)
            if err != nil {
                return err
            }
        }

        return nil
    })

    return err
}

func main() {
    sourceDir := "/etc"
    backupPath := "/tmp/backup.zip"

    fmt.Printf("Création du backup de %s vers %s\n", sourceDir, backupPath)

    if err := createBackup(sourceDir, backupPath); err != nil {
        fmt.Printf("Erreur: %v\n", err)
    } else {
        // Obtenir la taille du fichier
        info, _ := os.Stat(backupPath)
        fmt.Printf("Backup créé avec succès! Taille: %d octets\n", info.Size())
    }
}