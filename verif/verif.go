// check200.go
package main

import (
    "crypto/tls"
    "fmt"
    "net/http"
    "net/url"
    "os"
    "time"
)

func check200(rawURL string, timeout time.Duration) (int, error) {
    // Normalise si l'utilisateur oublie le schéma
    if _, err := url.ParseRequestURI(rawURL); err != nil || (!startsWithHTTP(rawURL)) {
        rawURL = "https://" + rawURL
    }

    client := &http.Client{
        Timeout: timeout,
        // Suivre redirections (par défaut), mais on garde la limite implicite
        Transport: &http.Transport{
            Proxy: http.ProxyFromEnvironment,
            // Sécurisé : vérif TLS activée (InsecureSkipVerify=false par défaut)
            TLSClientConfig: &tls.Config{
                MinVersion: tls.VersionTLS12,
            },
        },
    }

    // 1) HEAD
    req, _ := http.NewRequest(http.MethodHead, rawURL, nil)
    resp, err := client.Do(req)
    if err == nil {
        defer resp.Body.Close()
        if resp.StatusCode == http.StatusMethodNotAllowed || resp.StatusCode == http.StatusNotImplemented {
            // 2) Fallback GET si HEAD non supporté
            return doGET(client, rawURL)
        }
        return resp.StatusCode, nil
    }

    // Si HEAD échoue (certains serveurs), on tente GET
    return doGET(client, rawURL)
}

func doGET(client *http.Client, rawURL string) (int, error) {
    req2, _ := http.NewRequest(http.MethodGet, rawURL, nil)
    resp2, err2 := client.Do(req2)
    if err2 != nil {
        return 0, err2
    }
    defer resp2.Body.Close()
    return resp2.StatusCode, nil
}

func startsWithHTTP(s string) bool {
    return len(s) > 7 && (s[:7] == "http://" || (len(s) > 8 && s[:8] == "https://"))
}

func main() {
    if len(os.Args) < 2 {
        fmt.Fprintf(os.Stderr, "Usage: %s <url> [timeout_seconds]\n", os.Args[0])
        os.Exit(2)
    }
    rawURL := os.Args[1]
    timeout := 8 * time.Second
    if len(os.Args) >= 3 {
        if t, err := time.ParseDuration(os.Args[2] + "s"); err == nil {
            timeout = t
        }
    }

    code, err := check200(rawURL, timeout)
    if err != nil {
        fmt.Printf("❌ Non accessible: %v\n", err)
        os.Exit(1)
    }
    if code == http.StatusOK {
        fmt.Printf("✅ Accessible (HTTP %d)\n", code)
    } else {
        fmt.Printf("❌ Non accessible (HTTP %d)\n", code)
        os.Exit(1)
    }
}