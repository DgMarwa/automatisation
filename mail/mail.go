// send_alert.go
package main

import (
    "crypto/tls"
    "fmt"
    "log"
    "net"
    "net/smtp"
    "os"
    "strings"
)

func main() {
    if len(os.Args) < 4 {
        fmt.Fprintf(os.Stderr, "Usage: %s <to> <subject> <message>\n", os.Args[0])
        os.Exit(2)
    }
    to := os.Args[1]
    subject := os.Args[2]
    body := os.Args[3]

    host := getenvOrFail("SMTP_HOST")
    port := getenvOrFail("SMTP_PORT")
    user := getenvOrFail("SMTP_USER")
    pass := getenvOrFail("SMTP_PASS")

    from := user
    addr := net.JoinHostPort(host, port)

    // Connexion TCP
    conn, err := net.Dial("tcp", addr)
    if err != nil {
        log.Fatalf("Connexion SMTP échouée: %v", err)
    }
    defer conn.Close()

    c, err := smtp.NewClient(conn, host)
    if err != nil {
        log.Fatalf("Client SMTP: %v", err)
    }
    defer c.Quit()

    // STARTTLS
    tlsConfig := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
    if ok, _ := c.Extension("STARTTLS"); ok {
        if err := c.StartTLS(tlsConfig); err != nil {
            log.Fatalf("STARTTLS: %v", err)
        }
    }

    // AUTH
    if ok, _ := c.Extension("AUTH"); ok {
        auth := smtp.PlainAuth("", user, pass, host)
        if err := c.Auth(auth); err != nil {
            log.Fatalf("Auth SMTP: %v", err)
        }
    }

    // Entêtes + corps
    headers := map[string]string{
        "From":         from,
        "To":           to,
        "Subject":      subject,
        "MIME-Version": "1.0",
        "Content-Type": "text/plain; charset=UTF-8",
    }
    var msg strings.Builder
    for k, v := range headers {
        msg.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
    }
    msg.WriteString("\r\n")
    msg.WriteString(body)
    msg.WriteString("\r\n")

    // Envoi
    if err := c.Mail(from); err != nil {
        log.Fatalf("MAIL FROM: %v", err)
    }
    if err := c.Rcpt(to); err != nil {
        log.Fatalf("RCPT TO: %v", err)
    }
    w, err := c.Data()
    if err != nil {
        log.Fatalf("DATA: %v", err)
    }
    if _, err := w.Write([]byte(msg.String())); err != nil {
        log.Fatalf("Write DATA: %v", err)
    }
    if err := w.Close(); err != nil {
        log.Fatalf("Close DATA: %v", err)
    }

    fmt.Printf("✅ Alerte envoyée à %s\n", to)
}

func getenvOrFail(k string) string {
    v := os.Getenv(k)
    if v == "" {
        log.Fatalf("Variable d'environnement manquante: %s", k)
    }
    return v
}
