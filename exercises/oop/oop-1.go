package main

import (
	"fmt"
)

type Notifier interface {
	Notify(message string) string
}

type EmailNotification struct {
	Source string
	Email  string
}

type SMSNotification struct {
	Source  string
	PhoneNo string
}

func oop1Main() {
	fmt.Printf("\n")

	emailData := EmailNotification{
		Source: "Email",
		Email:  "luis@luis.com",
	}

	smsData := SMSNotification{
		Source:  "SMS",
		PhoneNo: "00 00000-0000",
	}

	message := "Nova mensagem."

	SendNotification(emailData, message)
	fmt.Printf("\n")
	SendNotification(smsData, message)
}

func (e EmailNotification) Notify(message string) string {
	return fmt.Sprintf("Message: %s (Source: %s - %s)", message, e.Source, e.Email)
}

func (s SMSNotification) Notify(message string) string {
	return fmt.Sprintf("Message: %s (Source: %s - %s)", message, s.Source, s.PhoneNo)
}

func SendNotification(n Notifier, message string) {
	fmt.Print(n.Notify(message))
}
