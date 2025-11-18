# disk_check.py
import os
import sys
import argparse
import shutil

def check_disk(path: str, threshold: float) -> int:
    total, used, free = shutil.disk_usage(path)
    # free renvoyé ici = espace réellement libre (similaire à "Avail")
    if total == 0:
        print(f"Erreur: espace total nul pour {path}", file=sys.stderr)
        return 2
    free_pct = free / total * 100.0
    if free_pct < threshold:
        print(f"🚨 Alerte: espace libre {free_pct:.2f}% < {threshold:.2f}% sur {path} (free={free}, total={total})")
        return 1
    else:
        print(f"✅ OK: espace libre {free_pct:.2f}% ≥ {threshold:.2f}% sur {path}")
        return 0

def main():
    parser = argparse.ArgumentParser(description="Surveille l'espace disque et alerte si le libre est sous le seuil.")
    parser.add_argument("--path", default=os.sep, help="Point de montage ou dossier à vérifier (défaut: / sur Unix, \\ sur Windows)")
    parser.add_argument("--threshold", type=float, default=10.0, help="Seuil d'alerte en % d'espace libre (défaut: 10)")
    args = parser.parse_args()
    rc = check_disk(args.path, args.threshold)
    sys.exit(rc)

if __name__ == "__main__":
    main()