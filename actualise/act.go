// add_cron_daily.go
package main

import (
    "bytes"
    "fmt"
    "os"
    "os/exec"
    "strings"
)

func main() {
    scriptPath := "/opt/scripts/mon_script.sh"
    logPath := "/var/log/mon_script.log"
    cronID := "DAILY_SCRIPT_EXAMPLE"

    if len(os.Args) >= 2 {
        scriptPath = os.Args[1]
    }
    if len(os.Args) >= 3 {
        logPath = os.Args[2]
    }
    if len(os.Args) >= 4 {
        cronID = os.Args[3]
    }

    cronLine := fmt.Sprintf("0 2 * * * /usr/bin/env bash %s >> %s 2>&1 # CRON_ID=%s", scriptPath, logPath, cronID)

    current, _ := exec.Command("crontab", "-l").Output() // si erreur → pas de crontab
    lines := strings.Split(string(current), "\n")
    var filtered []string
    for _, l := range lines {
        if !strings.Contains(l, "CRON_ID="+cronID) && strings.TrimSpace(l) != "" {
            filtered = append(filtered, l)
        }
    }
    filtered = append(filtered, cronLine)
    newCrontab := strings.Join(filtered, "\n") + "\n"

    cmd := exec.Command("crontab", "-")
    cmd.Stdin = bytes.NewBufferString(newCrontab)
    out, err := cmd.CombinedOutput()
    if err != nil {
        fmt.Fprintf(os.Stderr, "❌ Échec de l'installation crontab: %v\n%s\n", err, string(out))
        os.Exit(1)
    }
    fmt.Printf("✅ Tâche planifiée ajoutée/actualisée : %s\n", cronLine)
}
