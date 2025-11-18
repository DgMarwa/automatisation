#!/usr/bin/env python3
# count_processes.py
import sys
import subprocess

def count_user_processes(username):
    try:
        output = subprocess.check_output(["ps", "-u", username, "-o", "pid="], text=True)
        lines = output.strip().splitlines()
        return len(lines)
    except subprocess.CalledProcessError as e:
        print(f"❌ Erreur: utilisateur '{username}' introuvable ou ps a échoué.")
        return -1

if __name__ == "__main__":
    if len(sys.argv) < 2:
        print(f"Usage: {sys.argv[0]} <nom_utilisateur>")
        sys.exit(2)
    user = sys.argv[1]
    count = count_user_processes(user)
    if count >= 0:
        print(f"👤 Utilisateur '{user}' a {count} processus en cours.")