#!/usr/bin/env python3
# add_cron_daily.py (version améliorée)
import os
import sys
import shlex
import subprocess
from tempfile import NamedTemporaryFile

DEFAULT_PATH = "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"

def abspath_or_fail(p: str) -> str:
    """Transforme en chemin absolu et vérifie qu'il n'est pas vide."""
    if not p:
        raise ValueError("Chemin vide")
    return p if p.startswith("/") else os.path.abspath(p)

def main():
    # Arguments
    script_path = sys.argv[1] if len(sys.argv) >= 2 else "/opt/scripts/mon_script.sh"
    log_path = sys.argv[2] if len(sys.argv) >= 3 else "/var/log/mon_script.log"
    cron_id = sys.argv[3] if len(sys.argv) >= 4 else "DAILY_SCRIPT_EXAMPLE"
    add_path_line = os.getenv("ADD_CRON_PATH", "0") in ("1", "true", "yes", "on")

    # Normalise et sécurise
    script_path = abspath_or_fail(script_path)
    log_path = abspath_or_fail(log_path)
    # Quote pour cron (préserve espaces)
    q_script = shlex.quote(script_path)
    q_log = shlex.quote(log_path)
    q_cron_id = "".join(ch for ch in cron_id if ch.isalnum() or ch in ("_", "-", "."))  # hygiène

    # Avertissement si script non présent (on laisse tout de même créer la tâche)
    if not os.path.exists(script_path):
        print(f"⚠️  Attention: le script {script_path} n'existe pas (la tâche sera ajoutée quand même).")
    elif not os.access(script_path, os.X_OK):
        print(f"⚠️  Attention: le script {script_path} n'est pas exécutable (chmod +x).")

    # Ligne cron (tous les jours à 02:00)
    cron_line = f"0 2 * * * /usr/bin/env bash {q_script} >> {q_log} 2>&1 # CRON_ID={q_cron_id}"

    # Lire la crontab existante
    try:
        current = subprocess.check_output(["crontab", "-l"], stderr=subprocess.STDOUT, text=True)
    except subprocess.CalledProcessError:
        current = ""

    lines = [l.rstrip() for l in current.splitlines()]

    # Option : ajouter une ligne PATH si aucune n'existe déjà
    has_path = any(l.startswith("PATH=") for l in lines)
    new_lines = []
    if add_path_line and not has_path:
        new_lines.append(f"PATH={DEFAULT_PATH}")

    # Supprimer anciennes entrées portant le même CRON_ID
    for l in lines:
        if f"CRON_ID={q_cron_id}" not in l.strip():
            new_lines.append(l)

    # Ajouter notre ligne
    new_lines.append(cron_line)

    # Nettoyage lignes vides consécutives
    final_lines = []
    for l in new_lines:
        if l.strip() == "":
            if final_lines and final_lines[-1].strip() == "":
                continue
        final_lines.append(l)
    # S'assure d'une fin par newline
    payload = "\n".join([l for l in final_lines if l is not None]) + "\n"

    # Installer la crontab
    with NamedTemporaryFile("w", delete=False) as tf:
        tf.write(payload)
        temp_path = tf.name
    try:
        subprocess.check_call(["crontab", temp_path])
    finally:
        os.remove(temp_path)

    print("✅ Tâche planifiée ajoutée/actualisée :")
    print(cron_line)
    if add_path_line and not has_path:
        print(f"ℹ️  Ligne PATH ajoutée: PATH={DEFAULT_PATH}")

if __name__ == "__main__":
    main()
