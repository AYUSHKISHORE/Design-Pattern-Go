package main

import "fmt"

type EmailNotifier struct{}

func (e EmailNotifier) Send(to string, message string) error {
	fmt.Printf("Sending EMAIL to %s: %s\n", to, message)
	return nil
}

type SMSNotifier struct{}

func (s SMSNotifier) Send(to string, message string) error {
	fmt.Printf("Sending SMS to %s: %s\n", to, message)
	return nil
}

type UserService struct{}

func (u UserService) SendWelcomeMessage(name string, channel string) error {
	if channel == "email" {
		notifier := EmailNotifier{}
		return notifier.Send(name, "Welcome!")
	} else if channel == "sms" {
		notifier := SMSNotifier{}
		return notifier.Send(name, "Welcome!")
	}

	return fmt.Errorf("unsupported channel")
}

func main() {
	service := UserService{}

	err := service.SendWelcomeMessage("Ayush", "email")
	if err != nil {
		fmt.Println("error:", err)
	}

	err = service.SendWelcomeMessage("Akash", "sms")
	if err != nil {
		fmt.Println("error:", err)
	}
}

/*
o/p

Sending EMAIL to Ayush: Welcome!
Sending SMS to Akash: Welcome!
*/
