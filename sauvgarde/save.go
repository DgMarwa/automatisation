package main

import (
    "archive/zip"
    "fmt"
    "io"
    "os"
    "path/filepath"
)

func main() {
    sourceDir := "/etc"
    zipFile := "/tmp/backup.zip"

    // Crée le fichier ZIP
    zipWriter, err := os.Create(zipFile)
    if err != nil {
        panic(err)
    }
    defer zipWriter.Close()

    archive := zip.NewWriter(zipWriter)
    defer archive.Close()

    filepath.Walk(sourceDir, func(path string, info os.FileInfo, err error) error {
        if err != nil {
            return err
        }
        if !info.IsDir() {
            relPath, _ := filepath.Rel(sourceDir, path)
            file, err := os.Open(path)
            if err != nil {
                return err
            }
            defer file.Close()

            writer, err := archive.Create(relPath)
            if err != nil {
                return err
            }
            _, err = io.Copy(writer, file)
            return err
        }
        return nil
    })

    fmt.Println("Archive créée :", zipFile)
}