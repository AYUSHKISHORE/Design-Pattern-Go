# Dependency Injection (DI) vs Non-DI in Go

This README explains the difference between **Dependency Injection (DI)** and **Non-DI** logic in Go using simple examples.

---

## 1. What is a Dependency?

A **dependency** is something your code needs in order to do its work.

Example:

- A `UserService` needs a notifier to send messages.
- That notifier can be `EmailNotifier`, `SMSNotifier`, etc.

So here, the **notifier** is the dependency.

---

## 2. What is Dependency Injection?

**Dependency Injection** means:

> Instead of creating the dependency inside the code, you pass it from outside.

This helps your code become:

- easier to test
- easier to change
- less tightly coupled
- easier to maintain

## 2.1 Important Beginner Concepts

### Why does a function take an interface, but we pass a struct?

Example:

```go
func NewUserService(n Notifier) UserService
```

and we call it like this:

```go
service := NewUserService(EmailNotifier{})
```

This works because `EmailNotifier` has the required `Send` method.

So even though the function expects a `Notifier` interface, Go allows `EmailNotifier{}` to be passed because it satisfies that interface.

> Since `EmailNotifier` has the required `Send` method, Go allows it to be used where `Notifier` is expected.

---

### Any type that has this method implements the interface

```go
type Notifier interface {
	Send(to string, message string) error
}
```

That means:

- any type that has this exact method
- automatically implements the `Notifier` interface in Go

There is no need to write `implements` like in some other languages.

Example:

```go
type EmailNotifier struct{}
type SMSNotifier struct{}

func (e EmailNotifier) Send(to string, message string) error {
	return nil
}

func (s SMSNotifier) Send(to string, message string) error {
	return nil
}
```

Both `EmailNotifier` and `SMSNotifier` implement `Notifier`.

---

### Method vs Function

A **method** is a function attached to a type.

Example:

```go
func (e EmailNotifier) Send(to string, message string) error {
	return nil
}
```

Here:

- `Send` is the method
- `EmailNotifier` is the type
- `(e EmailNotifier)` is the receiver

So:

> A method is a function attached to a type.

A normal function is not attached to any type.

Example:

```go
func NewUserService(n Notifier) UserService {
	return UserService{notifier: n}
}
```

---

## 2.2 Dependency Inversion Principle (DIP)

The **Dependency Inversion Principle (DIP)** is one of the **SOLID principles**.

It says:

> High-level modules should not depend on low-level modules.  
> Both should depend on abstractions.

and

> Abstractions should not depend on details.  
> Details should depend on abstractions.

### Easy meaning

Instead of writing code that depends directly on a concrete type like `EmailNotifier`, we should depend on an abstraction like `Notifier`.

That way, the high-level business logic does not care about the exact implementation.

---

### In this example

#### Low-level modules
These are the concrete implementations:

```go
type EmailNotifier struct{}
type SMSNotifier struct{}
```

#### Abstraction
This is the interface:

```go
type Notifier interface {
	Send(to string, message string) error
}
```

#### High-level module
This is the business logic:

```go
type UserService struct {
	notifier Notifier
}
```

Here, `UserService` does **not** depend directly on `EmailNotifier` or `SMSNotifier`.

It depends on the `Notifier` interface.

That is exactly where the code follows **DIP**.

---

### Why DIP is useful

DIP helps because:

- business logic becomes independent of concrete implementations
- code becomes easier to extend
- code becomes easier to test
- low-level details can change without changing high-level logic

For example, later you can add:

- `PushNotifier`
- `WhatsAppNotifier`
- `MockNotifier`

without changing `UserService`.

---

### DIP vs DI

These two are related, but they are not the same.

#### DIP
DIP is a **design principle**.

It says:

> depend on abstraction, not concrete implementation

Example:

```go
type UserService struct {
	notifier Notifier
}
```

#### DI
DI is a **technique**.

It says:

> give the dependency from outside instead of creating it inside

Example:

```go
service := NewUserService(EmailNotifier{})
```

So:

- **DIP** = what your code should depend on
- **DI** = how the dependency is provided

---

### Easy memory trick

- **DIP** = depend on interface
- **DI** = pass actual object from outside

---

### One-line interview answer for DIP

> Dependency Inversion Principle means high-level modules should depend on abstractions rather than concrete implementations, which reduces coupling and improves flexibility.

---


## 2.3 What is Abstraction?

**Abstraction** means:

> show only what is necessary and hide the internal details

### Easy real-life example

Think of a **car**.

When you drive a car, you use:

- steering
- brake
- accelerator

But you do not need to know:

- how the engine internally works
- how fuel combustion happens
- how the gearbox shifts internally

You only use the controls you need.

That is abstraction.

---

### In programming

Abstraction means your code says:

> I only care what this thing can do, not how it does it.

Example:

```go
type Notifier interface {
	Send(to string, message string) error
}
```

Here, `Notifier` is an abstraction.

Why?

Because it only tells us:

- what operation is available → `Send()`

It does not tell us:

- how email is sent
- how SMS is sent
- how push notification is sent

Those details are hidden inside concrete implementations.

---

### In this Go example

#### Abstraction

```go
type Notifier interface {
	Send(to string, message string) error
}
```

#### Implementations

```go
type EmailNotifier struct{}
type SMSNotifier struct{}
```

and their methods:

```go
func (e EmailNotifier) Send(to string, message string) error {
	return nil
}

func (s SMSNotifier) Send(to string, message string) error {
	return nil
}
```

#### Usage in service

```go
type UserService struct {
	notifier Notifier
}
```

Here, `UserService` only knows about the abstraction `Notifier`.

It does not care whether the actual implementation is:

- `EmailNotifier`
- `SMSNotifier`
- `PushNotifier`

So `Notifier` hides the internal implementation details and exposes only the required behavior.

That is abstraction.

---

### Abstraction vs Implementation

- **Abstraction** = what to do
- **Implementation** = how to do it

In this example:

- `Notifier` = abstraction
- `EmailNotifier`, `SMSNotifier` = implementations

---

### Why abstraction is useful

Abstraction helps because:

- code becomes easier to understand
- code becomes easier to change
- business logic becomes independent of low-level details
- we can swap implementations without changing the main logic

For example, later we can add:

- `PushNotifier`
- `WhatsAppNotifier`
- `MockNotifier`

without changing the core `UserService` logic.

---

### One-line interview answer for abstraction

> Abstraction means exposing only essential behavior and hiding internal implementation details.


## 4. Non-DI Logic

In **Non-DI**, the service creates its dependency by itself.

### Example

```go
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
	} else {
		return fmt.Errorf("unsupported channel")
	}
}

func main() {
	service := UserService{}

	err := service.SendWelcomeMessage("Ayush", "email")
	if err != nil {
		fmt.Println("error:", err)
	}

	err = service.SendWelcomeMessage("Rahul", "sms")
	if err != nil {
		fmt.Println("error:", err)
	}
}
```

### Output

```text
Sending EMAIL to Ayush: Welcome!
Sending SMS to Rahul: Welcome!
```

### Problem with Non-DI

Here, `UserService` is directly creating `EmailNotifier` or `SMSNotifier`.

That means:

- `UserService` is tightly coupled to concrete implementations
- adding a new notifier requires changing business logic
- testing becomes harder
- code becomes harder to extend as the application grows

---

## 5. DI Logic

In **DI**, the dependency is passed from outside.

### Example

```go
package main

import "fmt"

type Notifier interface {
	Send(to string, message string) error
}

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
	emailService := NewUserService(EmailNotifier{})
	err := emailService.SendWelcomeMessage("Ayush")
	if err != nil {
		fmt.Println("error:", err)
	}

	smsService := NewUserService(SMSNotifier{})
	err = smsService.SendWelcomeMessage("Rahul")
	if err != nil {
		fmt.Println("error:", err)
	}
}
```

### Output

```text
Sending EMAIL to Ayush: Welcome!
Sending SMS to Rahul: Welcome!
```

---

## 6. Why DI is Better

With DI:

- `UserService` does not care whether the notifier is email, SMS, or push
- `UserService` depends on **behavior** (`Notifier`), not a concrete type
- new implementations can be added without changing service logic
- testing becomes easy because mock dependencies can be injected

---

## 7. Core Idea

### Non-DI

```go
notifier := EmailNotifier{}
```

The service creates the dependency by itself.

### DI

```go
service := NewUserService(EmailNotifier{})
```

The dependency is created outside and injected into the service.

---

## 8. Tight Coupling vs Loose Coupling

### Non-DI = Tight Coupling
`UserService` is directly connected to `EmailNotifier` and `SMSNotifier`.

### DI = Loose Coupling
`UserService` only depends on the `Notifier` interface.

That means the implementation can change without changing the service code.

---

## 9. Testing Advantage of DI

Suppose you want to test `UserService`.

With DI, you can pass a fake notifier.

### Example Mock

```go
package main

import "fmt"

type Notifier interface {
	Send(to string, message string) error
}

type MockNotifier struct{}

func (m MockNotifier) Send(to string, message string) error {
	fmt.Println("Mock send called")
	return nil
}

type UserService struct {
	notifier Notifier
}

func NewUserService(n Notifier) UserService {
	return UserService{notifier: n}
}

func (u UserService) SendWelcomeMessage(name string) error {
	return u.notifier.Send(name, "Welcome!")
}
```

Now testing becomes easy because real email or SMS logic is not required.

---

## 10. DI Does Add Some Code

Yes, DI may add:

- an interface
- a constructor
- a struct field
- mock implementations for testing

So for very small programs, DI can feel like extra code.

But for medium and large applications, DI is usually worth it because it improves:

- scalability
- maintainability
- flexibility
- testability

---

## 11. Quick Comparison Table

| Feature | Non-DI | DI |
|---|---|---|
| Dependency creation | Inside the service | Outside the service |
| Coupling | Tight | Loose |
| Flexibility | Low | High |
| Testability | Harder | Easier |
| Maintainability | Lower | Better |
| Best for | Small/simple code | Medium/large codebases |

---

## 12. Easy Memory Trick

- **Dependency** = what your code needs
- **Injection** = giving it from outside

So:

> **Dependency Injection = giving needed things from outside**

---

## 13. Different Types of Dependency Injection

There are a few common ways to do DI.

### 1. Constructor Injection
Dependency is passed when creating the object.

```go
func NewUserService(n Notifier) UserService {
	return UserService{notifier: n}
}
```

This is the most common and cleanest approach in Go.

---

### 2. Field Injection
Dependency is assigned directly to a struct field after creation.

```go
service := UserService{}
service.notifier = EmailNotifier{}
```

This works, but it is less controlled because the object can exist in an incomplete state before the dependency is set.

---

### 3. Method Injection
Dependency is passed into a method when needed.

```go
func (u UserService) SendWelcomeMessage(name string, n Notifier) error {
	return n.Send(name, "Welcome!")
}
```

This is useful when a dependency is needed only for one specific method call instead of the whole struct.

---

### 4. Interface-Based Injection
This is not a separate mechanism like constructor or field injection, but an important style.

Here, the dependency is accepted as an interface instead of a concrete type.

```go
type UserService struct {
	notifier Notifier
}
```

This makes the code more flexible because any type implementing `Notifier` can be injected.

---

### Which type is most common in Go?

In Go, the most common and preferred style is:

- **constructor injection**
- using **interfaces where flexibility is needed**

That keeps the code simple, explicit, and testable.

## 14. Final Summary

### Non-DI
- service creates its own dependency
- simple at first
- tightly coupled
- harder to test and extend

### DI
- dependency is passed from outside
- cleaner design
- loosely coupled
- easier to test and maintain

---

## 15. One-Line Interview Answer

> Dependency Injection is a design technique where dependencies are provided to a class or struct from outside instead of being created internally, which improves flexibility, testability, and maintainability.
