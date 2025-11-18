# check200.py
import sys
import requests

def normalize(url: str) -> str:
    if not url.startswith(("http://", "https://")):
        return "https://" + url
    return url

def check_200(url: str, timeout: float = 8.0) -> int:
    url = normalize(url)
    headers = {"User-Agent": "healthcheck/1.0"}
    try:
        # 1) HEAD (follow redirects)
        r = requests.head(url, allow_redirects=True, timeout=timeout, headers=headers)
        if r.status_code in (405, 501):  # HEAD non supporté
            r = requests.get(url, allow_redirects=True, timeout=timeout, headers=headers)
        return r.status_code
    except requests.RequestException as e:
        print(f"❌ Non accessible: {e}")
        sys.exit(1)

if __name__ == "__main__":
    if len(sys.argv) < 2:
        print(f"Usage: {sys.argv[0]} <url> [timeout_seconds]")
        sys.exit(2)
    url = sys.argv[1]
    timeout = float(sys.argv[2]) if len(sys.argv) >= 3 else 8.0
    code = check_200(url, timeout)
    if code == 200:
        print(f"✅ Accessible (HTTP {code})")
    else:
        print(f"❌ Non accessible (HTTP {code})")
        sys.exit(1)