# send_alert.py
import os
import smtplib
import sys
from email.message import EmailMessage

def getenv_or_fail(k: str) -> str:
    v = os.getenv(k)
    if not v:
        print(f"Variable d'environnement manquante: {k}", file=sys.stderr)
        sys.exit(2)
    return v

def main():
    if len(sys.argv) < 4:
        print(f"Usage: {sys.argv[0]} <to> <subject> <message>", file=sys.stderr)
        sys.exit(2)

    to_addr = sys.argv[1]
    subject = sys.argv[2]
    body = sys.argv[3]

    host = getenv_or_fail("SMTP_HOST")
    port = int(getenv_or_fail("SMTP_PORT"))
    user = getenv_or_fail("SMTP_USER")
    password = getenv_or_fail("SMTP_PASS")

    msg = EmailMessage()
    msg["From"] = user
    msg["To"] = to_addr
    msg["Subject"] = subject
    msg.set_content(body)

    try:
        with smtplib.SMTP(host, port, timeout=15) as s:
            s.ehlo()
            s.starttls()  # STARTTLS
            s.ehlo()
            s.login(user, password)
            s.send_message(msg)
        print(f"✅ Alerte envoyée à {to_addr}")
    except Exception as e:
        print(f"❌ Échec de l'envoi: {e}", file=sys.stderr)
        sys.exit(1)

if __name__ == "__main__":
    main()