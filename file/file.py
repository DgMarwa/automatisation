import os

def human_size(size):
    """Convertit une taille en octets vers une forme lisible (Ko, Mo, Go, etc.)."""
    for unit in ['B','KB','MB','GB','TB']:
        if size < 1024:
            return f"{size:.1f} {unit}"
        size /= 1024
    return f"{size:.1f} PB"

def get_top_files(path='.', top_n=5):
    """Retourne les N plus gros fichiers dans le dossier donné."""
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