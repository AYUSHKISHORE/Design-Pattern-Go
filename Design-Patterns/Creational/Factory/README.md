# Creational Pattern 1 — Factory Method (**Must know**)

## 1. Pattern Name
**Factory Method**

## 2. Intent

### What problem it solves
Sometimes your code needs to create different concrete objects depending on:
- config
- environment
- request type
- input format
- provider choice

If you create those objects directly everywhere, your code becomes tightly coupled and messy.

### Why we use it
Factory Method moves object creation to one place and returns a common interface.

So instead of saying:

> “create this exact struct here”

you say:

> “give me an object that can do this job”

That is the key interview idea.

## 3. Real-world analogy

Think of a **cab booking app**.

You ask for a ride.
The system decides whether to send:
- Mini
- Sedan
- SUV

You do not manually construct the car object.
You just ask for a ride type, and the system gives the right one.

That is Factory Method.

## 4. When to use it

### Practical backend use cases
- selecting DB implementation: MySQL / PostgreSQL
- selecting storage backend: S3 / local / GCS
- selecting notifier: email / SMS / push
- selecting parser: JSON / XML / CSV
- selecting payment gateway client
- selecting cloud provider client

### In Go services
Very common when:
- your service depends on interfaces
- implementation is selected from config
- you want to keep business logic independent from concrete implementations

## 5. When not to use it

Do not use Factory Method when:
- only one implementation exists
- object creation is trivial
- constructor is already simple and readable
- adding factory only adds indirection

### Common misuse
People create factories just because they heard “patterns are good.”

That is wrong.

If this is enough:

```go
repo := &UserRepo{}
```

then don’t invent a factory.

## 6. Go implementation

### Example: notification system

We want a common interface `Notifier`, and based on channel, we return the right implementation.

```go
package main

import (
    "errors"
    "fmt"
)

type Notifier interface {
    Send(to string, message string) error
}

type EmailNotifier struct{}

func (e EmailNotifier) Send(to string, message string) error {
    fmt.Printf("Sending EMAIL to %s: %s
", to, message)
    return nil
}

type SMSNotifier struct{}

func (s SMSNotifier) Send(to string, message string) error {
    fmt.Printf("Sending SMS to %s: %s
", to, message)
    return nil
}

type PushNotifier struct{}

func (p PushNotifier) Send(to string, message string) error {
    fmt.Printf("Sending PUSH to %s: %s
", to, message)
    return nil
}

func NewNotifier(channel string) (Notifier, error) {
    switch channel {
    case "email":
        return EmailNotifier{}, nil
    case "sms":
        return SMSNotifier{}, nil
    case "push":
        return PushNotifier{}, nil
    default:
        return nil, errors.New("unsupported notification channel")
    }
}

func main() {
    notifier, err := NewNotifier("sms")
    if err != nil {
        panic(err)
    }

    err = notifier.Send("Ayush", "Your OTP is 123456")
    if err != nil {
        panic(err)
    }
}
```

## 7. Code explanation step by step

### Step 1: define the abstraction
```go
type Notifier interface {
    Send(to string, message string) error
}
```

This says:
any notifier must know how to send a message.

Business logic should depend on this interface, not concrete types.

### Step 2: create concrete implementations
```go
type EmailNotifier struct{}
type SMSNotifier struct{}
type PushNotifier struct{}
```

Each one implements `Send()` differently.

That means they are interchangeable from the caller’s point of view.

### Step 3: create the factory method
```go
func NewNotifier(channel string) (Notifier, error)
```

This is the core.

It hides:
- which concrete type is chosen
- how object is created
- future changes in creation logic

The caller only asks for a `Notifier`.

### Step 4: use it in main
```go
notifier, err := NewNotifier("sms")
```

Now business code is decoupled from concrete implementation.

This helps:
- testing
- maintainability
- extensibility

## 8. Why this is useful in interviews

Interviewers like this pattern because it shows you understand:
- abstraction
- decoupling
- config-driven systems
- extensibility

If tomorrow you add `WhatsAppNotifier`, you only update the factory and new type.

You do **not** rewrite all calling code.

That is the real value.

## 9. Pros and cons

### Benefits
- centralizes creation logic
- reduces tight coupling
- makes code extensible
- makes testing easier
- supports dependency inversion

### Trade-offs
- adds one extra abstraction layer
- large factory can become a big switch statement
- can be unnecessary for simple code

### Note
- Dependency Injection is not used here. (DI means injecting dependency from outside and we are not injecting anything here)

## 10. Interview-ready explanation

> Factory Method is a creational pattern used when object creation depends on runtime conditions or configuration. Instead of creating concrete types everywhere, we centralize creation in one function and return a common interface. In Go, this is often implemented as a `NewX(...)` function that returns an interface like a notifier, storage backend, or parser. It improves decoupling and makes the system easier to extend and test.

## 11. Common interview follow-up questions

### Q1. Why not just create the object directly?
Because direct creation couples the caller to a concrete type. If implementation changes later, many places must change.

### Q2. Is Factory Method always a class in Go?
No. In Go, it is usually just a constructor-style function like:

```go
NewNotifier(...)
```

### Q3. What principle does this support?
Mainly:
- dependency inversion (not dependency Injection)
- open/closed principle
- separation of concerns

### Q4. What is the risk of overusing it?
You may add useless indirection for simple object creation.

## Quick recap

### In one line
Factory Method = **choose and create the right object behind a common interface**

### Memory trick
Ask:
> “Do I need to decide which implementation to create?”

If yes, think **Factory Method**.

---
