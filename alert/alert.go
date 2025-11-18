// disk_check.go
package main

import (
    "flag"
    "fmt"
    "os"
    "syscall"
)

func diskUsage(path string) (total, free uint64, err error) {
    var stat syscall.Statfs_t
    if err := syscall.Statfs(path, &stat); err != nil {
        return 0, 0, err
    }
    total = stat.Blocks * uint64(stat.Bsize)
    free = stat.Bavail * uint64(stat.Bsize) // espace libre dispo pour utilisateurs non-root
    return total, free, nil
}

func main() {
    var path string
    var threshold float64
    flag.StringVar(&path, "path", "/", "Point de montage ou dossier à vérifier")
    flag.Float64Var(&threshold, "threshold", 10.0, "Seuil d'alerte en % d'espace libre")
    flag.Parse()

    total, free, err := diskUsage(path)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Erreur: impossible de lire l’espace disque pour %s: %v\n", path, err)
        os.Exit(2)
    }
    if total == 0 {
        fmt.Fprintf(os.Stderr, "Erreur: espace total nul pour %s\n", path)
        os.Exit(2)
    }

    freePct := (float64(free) / float64(total)) * 100.0
    if freePct < threshold {
        fmt.Printf("🚨 Alerte: espace libre %.2f%% < %.2f%% sur %s (free=%d, total=%d)\n",
            freePct, threshold, path, free, total)
        os.Exit(1)
    } else {
        fmt.Printf("✅ OK: espace libre %.2f%% ≥ %.2f%% sur %s\n", freePct, threshold, path)
    }
}