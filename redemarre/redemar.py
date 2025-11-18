# restart_service.py
import sys
import subprocess

def restart_service(service: str) -> int:
    try:
        print(f"🔄 Tentative de redémarrage du service '{service}'...")
        subprocess.run(["systemctl", "restart", service], check=True)
        print(f"✅ Service '{service}' redémarré avec succès.")
        return 0
    except subprocess.CalledProcessError as e:
        print(f"❌ Échec du redémarrage du service '{service}': {e}")
        return 1

if __name__ == "__main__":
    if len(sys.argv) < 2:
        print(f"Usage: {sys.argv[0]} <nom_du_service>")
        sys.exit(2)
    sys.exit(restart_service(sys.argv[1]))