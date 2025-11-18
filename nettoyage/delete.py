import os
import time

log_dir = "C:\\Auto\\nettoyage\\"  # Dossier Windows
days = 7
now = time.time()

if not os.path.exists(log_dir):
    print(f"Erreur: le chemin n'existe pas: {log_dir}")
else:
    for filename in os.listdir(log_dir):
        file_path = os.path.join(log_dir, filename)
        if os.path.isfile(file_path):
            if now - os.path.getmtime(file_path) > days * 86400:
                print(f"Suppression : {file_path}")
                os.remove(file_path)