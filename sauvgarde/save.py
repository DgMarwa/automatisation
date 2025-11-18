import shutil

# Dossier à sauvegarder
source_dir = "/etc"
# Chemin de l'archive (sans extension)
archive_path = "/tmp/backup"

# Crée une archive ZIP
shutil.make_archive(archive_path, 'zip', source_dir)

print(f"Archive créée : {archive_path}.zip")