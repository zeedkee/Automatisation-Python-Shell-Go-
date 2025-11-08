package main

import (
    "fmt"
    "net/smtp"
    "strings"
)

func sendAlertEmail(subject, message, toEmail string) error {
    from := "alert@system.com"
    smtpServer := "localhost"
    smtpPort := "25"

    // Préparer le message
    body := "To: " + toEmail + "\r\n" +
        "Subject: " + subject + "\r\n" +
        "\r\n" + message + "\r\n"

    // Envoyer l'email
    err := smtp.SendMail(
        smtpServer+":"+smtpPort,
        nil,
        from,
        []string{toEmail},
        []byte(body),
    )

    return err
}

func main() {
    subject := "Alerte Système"
    message := "Une alerte système a été déclenchée. Veuillez vérifier."
    toEmail := "admin@example.com"

    fmt.Printf("Envoi d'email d'alerte à %s...\n", toEmail)

    if err := sendAlertEmail(subject, message, toEmail); err != nil {
        fmt.Printf("❌ Erreur lors de l'envoi de l'email: %v\n", err)
    } else {
        fmt.Printf("✅ Email d'alerte envoyé à %s\n", toEmail)
    }
}