// top_files.go
package main

import (
    "fmt"
    "os"
    "path/filepath"
    "sort"
)

type fileInfo struct {
    Name string
    Size int64
}

func humanSize(size int64) string {
    const unit = 1024
    if size < unit {
        return fmt.Sprintf("%d B", size)
    }
    div, exp := int64(unit), 0
    for n := size / unit; n >= unit; n /= unit {
        div *= unit
        exp++
    }
    return    files = append(files, fileInfo{path, info.Size()})
        return nil
    })
    if err != nil {
        fmt.Fprintf(os.Stderr, "Erreur: %v\n", err)
        os.Exit(1)
    }

    sort.Slice(files, func(i, j int) bool {
        return files[i].Size > files[j].Size
    })

    fmt.Println("📦 5 plus gros fichiers dans le dossier courant :")
    for i := 0; i < len(files) && i < 5; i++ {
    ```

---

## 2) Python (standard library)

```python
# top_files.py
import os

def human_size(size):
    for unit in ['B','KB','MB','GB','TB']:
        if size < 1024:
            return f"{size:.1f} {unit}"
        size /= 1024
    return f"{size:.1f} PB"

def get_top_files(path='.', top_n=5):
    files = []
    for root, _, filenames in os.walk(path):
        for name in filenames:
            try:
                full_path = os.path.join(root, name)
                size = os.path.getsize(full_path)
                files.append((full_path, size))
            except Exception:
                continue
    files.sort(key=lambda x: x[1], reverse=True)
    return files[:top_n]

if __name__ == "__main__":
    print("📦 5 plus gros fichiers dans le dossier courant :")
    for name, size in get_top_files():
        print(f" - {name} ({human_size(size)})")