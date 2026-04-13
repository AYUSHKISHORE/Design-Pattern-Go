package main

import "fmt"

// interface in Go defines behaviour
type Notifier interface {
	//Any Type that has this method implements the notifier interface
	Send(to string, message string) error
}

type EmailNotifier struct{}

// Method - is a function attached to a type
// Send is the method of EmailNotifier
func (e EmailNotifier) Send(to string, message string) error {
	fmt.Printf("Sending EMAIL to %s: %s\n", to, message)
	return nil
}

type SMSNotifier struct{}

// Method - is a function attached to a type
// Send is the method of EmailNotifier
func (s SMSNotifier) Send(to string, message string) error {
	fmt.Printf("Sending SMS to %s: %s\n", to, message)
	return nil
}

type UserService struct {
	notifier Notifier
}

func NewUserService(n Notifier) UserService {
	return UserService{
		notifier: n,
	}
}

func (u UserService) SendWelcomeMessage(name string) error {
	return u.notifier.Send(name, "Welcome!")
}

func main() {
	//Function takes interface but we are passing a struct why?
	//Since EmailNotifier has the require send method, Go allows ti to be used where Notifier is expected.
	emailService := NewUserService(EmailNotifier{})
	err := emailService.SendWelcomeMessage("Ayush")
	if err != nil {
		fmt.Println("error:", err)
	}

	smsService := NewUserService(SMSNotifier{})
	err = smsService.SendWelcomeMessage("Akash")
	if err != nil {
		fmt.Println("error:", err)
	}
}

/*
O/P
Sending EMAIL to Ayush: Welcome!
Sending SMS to Akash: Welcome!

*/
