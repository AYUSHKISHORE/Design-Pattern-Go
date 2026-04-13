package main

import "fmt"

type Notifier interface {
	Send(to string, message string) error
}

type EmailNotifier struct{}

func (e EmailNotifier) Send(to string, message string) error {
	fmt.Printf("Sending Email to : %s, message : %s\n", to, message)
	return nil
}

type SMSNotifier struct{}

func (e SMSNotifier) Send(to string, message string) error {
	fmt.Printf("Sending SMS to : %s, message : %s\n", to, message)
	return nil
}

type PushNotifier struct{}

func (e PushNotifier) Send(to string, message string) error {
	fmt.Printf("Sending PushNotification to : %s, message : %s\n", to, message)
	return nil
}

//Partial abstraction as it is returning Notifier without giving actual details
func NewNotifier(medium string) (Notifier, error) {

	switch medium {
	case "sms":
		return SMSNotifier{}, nil

	case "email":
		return EmailNotifier{}, nil

	case "pn":
		return PushNotifier{}, nil

	default:
		return nil, fmt.Errorf("unsupported types {%v}", medium)
	}

}

func main() {

	smsNotifier, err := NewNotifier("sms")
	if err != nil {
		fmt.Printf("error = %v", err)
	} else {
		err = smsNotifier.Send("Ayush", "Welcome")
		if err == nil {
			fmt.Println("sms Successfully sent!")
		}
	}

	callNotifier, err := NewNotifier("call")
	if err != nil {
		fmt.Printf("error = %v", err)
	} else {
		err = callNotifier.Send("Ayush", "Welcome")
		if err == nil {
			fmt.Println("Call Successfully sent!")
		}
	}

}

/*
Note - DIP(Dependency Inversion Principle) is there partially
	- DI (Dependency Injection) is not there as we are not injecting anything here


O/P
Sending SMS to : Ayush, message : Welcome
sms Successfully sent!
error = unsupported types {call}
*/
