// restart_service.go
package main

import (
    "fmt"
    "os"
    "os/exec"
)

func restartService(service string) error {
    cmd := exec.Command("systemctl", "restart", service)
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    return cmd.Run()
}

func main() {
    if len(os.Args) < 2 {
        fmt.Fprintf(os.Stderr, "Usage: %s <nom_du_service>\n", os.Args[0])
        os.Exit(2)
    }
    service := os.Args[1]
    fmt.Printf("🔄 Tentative de redémarrage du service '%s'...\n", service)
    err := restartService(service)
    if err != nil {
        fmt.Fprintf(os.Stderr, "❌ Échec du redémarrage du service '%s': %v\n", service, err)
        os.Exit(1)
    }
    fmt.Printf("✅ Service '%s' redémarré avec succès.\n", service)
}