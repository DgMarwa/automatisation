// list_users.go
package main

import (
    "bufio"
    "fmt"
    "os/exec"
    "strings"
)

func main() {
    cmd := exec.Command("who")
    out, err := cmd.Output()
    if err != nil {
        fmt.Printf("❌ Erreur lors de l'exécution de 'who': %v\n", err)
        return
    }

    scanner := bufio.NewScanner(strings.NewReader(string(out)))
    fmt.Println("👥 Utilisateurs connectés :")
    for scanner.Scan() {
        line := scanner.Text()
        fields := strings.Fields(line)
        if len(fields) >= 1 {
            fmt.Printf(" - %s\n", fields[0])
        }
    }
}