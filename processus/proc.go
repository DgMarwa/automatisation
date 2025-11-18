// count_processes.go
package main

import (
    "fmt"
    "os"
    "os/exec"
    "strings"
)

func main() {
    if len(os.Args) < 2 {
        fmt.Fprintf(os.Stderr, "Usage: %s <nom_utilisateur>\n", os.Args[0])
        os.Exit(2)
    }
    user := os.Args[1]
    cmd := exec.Command("ps", "-u", user, "-o", "pid=")
    out, err := cmd.Output()
    if err != nil {
        fmt.Fprintf(os.Stderr, "❌ Erreur: utilisateur '%s' introuvable ou ps a échoué.\n", user)
        os.Exit(1)
    }
    lines := strings.Split(strings.TrimSpace(string(out)), "\n")
    count := len(lines)
    fmt.Printf("👤 Utilisateur '%s' a %d processus en cours.\n", user, count)
}