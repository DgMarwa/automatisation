package main

import (
    "fmt"
    "os"
    "path/filepath"
    "time"
)

func main() {
    logDir := "/var/log/myapp"
    days := 7
    cutoff := time.Now().AddDate(0, 0, -days)

    filepath.Walk(logDir, func(path string, info os.FileInfo, err error) error {
        if err != nil {
            return err
        }
        if !info.IsDir() && info.ModTime().Before(cutoff) {
            fmt.Println("Suppression :", path)
            os.Remove(path)
        }
        return nil
    })
}