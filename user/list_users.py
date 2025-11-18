# list_users.py
import subprocess

def get_logged_in_users():
    try:
        output = subprocess.check_output(["who"], text=True)
        users = set()
        for line in output.strip().split("\n"):
            parts = line.split()
            if parts:
                users.add(parts[0])
        return sorted(users)
    except subprocess.CalledProcessError as e:
        print(f"❌ Erreur: {e}")
        return []

if __name__ == "__main__":
    users = get_logged_in_users()
    if users:
        print("👥 Utilisateurs connectés :")
        for user in users:
            print(f" - {user}")
    else:
        print("Aucun utilisateur connecté.")