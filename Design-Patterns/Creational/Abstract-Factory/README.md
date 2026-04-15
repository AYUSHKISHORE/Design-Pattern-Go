# Abstract Factory Pattern in Go

This README explains the **Abstract Factory Design Pattern** in a simple, interview-focused way using **Go (Golang)**.

It combines:

- the core explanation from the creational patterns notes
- the difference between **Factory Method** and **Abstract Factory**
- the full AWS/GCP example
- code explanation
- interview-ready distinctions

---

## 1. Pattern Name

**Abstract Factory**

---

## 2. What problem does Abstract Factory solve?

Sometimes you do not need to create just **one object**.

You need to create a **set of related objects** that are meant to work together.

For example, for one cloud provider you may need:

- storage client
- queue client
- metrics client

For another provider, you need another matching set.

So instead of creating these concrete objects manually everywhere, we use an **Abstract Factory**.

---

## 3. Simple definition

> Abstract Factory is a creational design pattern used to create a family of related objects without tying business logic to concrete implementations.

---

## 4. Real-world analogy

Think of buying a **complete furniture set**.

If you choose:

- modern furniture set → modern chair, modern table, modern sofa
- classic furniture set → classic chair, classic table, classic sofa

You choose one factory, and it gives a **matching family** of products.

That is the idea of Abstract Factory.

---

## 5. The easiest way to distinguish it from Factory Method

Ask only one question:

> **Am I creating one object, or a matching set of related objects?**

### Factory Method
Creates **one product**

Example:

```go
notifier, err := NewNotifier("sms")
```

Here you are asking for **one object**.

Possible result:

- `EmailNotifier`
- `SMSNotifier`
- `PushNotifier`

So:

> **Factory Method = one factory → one product**

---

### Abstract Factory
Creates a **family of related products**

Example:

For AWS you may need:

- storage
- queue
- metrics

For GCP you may need:

- storage
- queue
- metrics

So:

> **Abstract Factory = one factory → many related products**

---

## 6. Super simple difference

### Factory Method
Say this in your head:

> “Give me one object of the right type.”

Example:

```go
NewNotifier("sms")
```

returns one object like `SMSNotifier`.

---

### Abstract Factory
Say this in your head:

> “Give me one matching set of related objects.”

Example:

- `AWSFactory` gives AWS storage + AWS queue
- `GCPFactory` gives GCP storage + GCP queue

That is Abstract Factory.

---

## 7. What does “object” mean here?

Here, **object** means the actual created thing / instance that your code uses.

In Go terms:

- **type / struct** = blueprint
- **object / value / instance** = actual created value

Example:

```go
type SMSNotifier struct{}
```

This is the type.

```go
notifier := SMSNotifier{}
```

This is the actual object/value/instance.

So when we say:

- Factory Method creates one object → something like `SMSNotifier{}`
- Abstract Factory creates multiple related objects → something like `AWSStorage{}` and `AWSQueue{}`

---

## 8. Why Abstract Factory is useful

Abstract Factory helps because:

- related objects stay consistent
- business logic stays decoupled
- switching providers becomes easy
- code becomes easier to extend

For example, if you choose `AWSFactory`, you should get AWS versions of everything:

- `AWSStorage`
- `AWSQueue`

If you choose `GCPFactory`, you should get GCP versions of everything:

- `GCPStorage`
- `GCPQueue`

This avoids accidental mixing like:

- AWS storage
- GCP queue

---

## 9. When should we use Abstract Factory?

Use Abstract Factory when:

- multiple related objects must be created together
- those objects belong to one provider/family
- you want a matching set of implementations
- business logic should stay independent of concrete providers

### Common backend examples

- AWS vs GCP service clients
- SQL vs NoSQL related repositories
- environment-specific components
- plugin ecosystems
- test factory vs production factory

---

## 10. When should we NOT use Abstract Factory?

Do not use it when:

- only one object is being created
- there is no real family of related objects
- simple factory is enough
- codebase is too small for this abstraction

### Important note

If only one product is created, the structure may resemble Abstract Factory, but in practice it is usually closer to **Factory Method**.

So the practical rule is:

- **one product** → Factory Method
- **multiple related products** → Abstract Factory

---

## 11. Full Code for Abstract Factory

```go
package main

import "fmt"

///////////////////////////////////////////////////////////////
// STEP 1: Define product interfaces
//
// These are the abstract product types.
// Business logic will depend on these interfaces,
// not on concrete AWS/GCP structs directly.
///////////////////////////////////////////////////////////////

// Storage is product type 1
type Storage interface {
	Save(file string)
}

// Queue is product type 2
type Queue interface {
	Publish(message string)
}

///////////////////////////////////////////////////////////////
// STEP 2: Create AWS product family
//
// These are AWS-specific concrete implementations
// of the product interfaces.
///////////////////////////////////////////////////////////////

// AWSStorage is AWS version of Storage
type AWSStorage struct{}

func (a AWSStorage) Save(file string) {
	fmt.Println("Saving file to AWS S3:", file)
}

// AWSQueue is AWS version of Queue
type AWSQueue struct{}

func (a AWSQueue) Publish(message string) {
	fmt.Println("Publishing message to AWS SQS:", message)
}

///////////////////////////////////////////////////////////////
// STEP 3: Create GCP product family
//
// These are GCP-specific concrete implementations
// of the same product interfaces.
///////////////////////////////////////////////////////////////

// GCPStorage is GCP version of Storage
type GCPStorage struct{}

func (g GCPStorage) Save(file string) {
	fmt.Println("Saving file to GCP Cloud Storage:", file)
}

// GCPQueue is GCP version of Queue
type GCPQueue struct{}

func (g GCPQueue) Publish(message string) {
	fmt.Println("Publishing message to GCP Pub/Sub:", message)
}

///////////////////////////////////////////////////////////////
// STEP 4: Define the Abstract Factory
//
// This is the most important part.
// It says:
// "Any cloud factory should know how to create
// a Storage and a Queue."
//
// This is called Abstract Factory because it is
// an abstraction for creating a FAMILY of related products.
///////////////////////////////////////////////////////////////

type CloudFactory interface {
	CreateStorage() Storage
	CreateQueue() Queue
}

///////////////////////////////////////////////////////////////
// STEP 5: Create concrete factories
//
// Each concrete factory returns a MATCHING FAMILY.
//
// AWSFactory returns:
// - AWSStorage
// - AWSQueue
//
// GCPFactory returns:
// - GCPStorage
// - GCPQueue
///////////////////////////////////////////////////////////////

// AWSFactory creates AWS family
type AWSFactory struct{}

func (a AWSFactory) CreateStorage() Storage {
	return AWSStorage{}
}

func (a AWSFactory) CreateQueue() Queue {
	return AWSQueue{}
}

// GCPFactory creates GCP family
type GCPFactory struct{}

func (g GCPFactory) CreateStorage() Storage {
	return GCPStorage{}
}

func (g GCPFactory) CreateQueue() Queue {
	return GCPQueue{}
}

///////////////////////////////////////////////////////////////
// STEP 6: Business logic
//
// Business logic depends only on abstractions:
// - CloudFactory
// - Storage
// - Queue
//
// It does NOT care whether the actual provider is AWS or GCP.
///////////////////////////////////////////////////////////////

func runApp(factory CloudFactory) {
	// Ask the factory to create a matching family of products
	storage := factory.CreateStorage()
	queue := factory.CreateQueue()

	// Use the products through interfaces
	storage.Save("resume.pdf")
	queue.Publish("file uploaded")
}

///////////////////////////////////////////////////////////////
// STEP 7: Main
//
// Change only one line to switch the whole product family.
//
// AWSFactory  -> AWSStorage + AWSQueue
// GCPFactory  -> GCPStorage + GCPQueue
///////////////////////////////////////////////////////////////

func main() {
	// Choose one family
	var factory CloudFactory = AWSFactory{}
	// var factory CloudFactory = GCPFactory{}

	runApp(factory)
}
```

---

## 12. Code explanation step by step

### Step 1: Define product interfaces

```go
type Storage interface {
	Save(file string)
}

type Queue interface {
	Publish(message string)
}
```

These are the **product abstractions**.

That means business logic only knows:

- storage can save
- queue can publish

It does not care whether the real object is AWS or GCP.

---

### Step 2: Create concrete product families

AWS family:

- `AWSStorage`
- `AWSQueue`

GCP family:

- `GCPStorage`
- `GCPQueue`

These are the concrete implementations.

Each family is internally consistent.

---

### Step 3: Define the abstract factory

```go
type CloudFactory interface {
	CreateStorage() Storage
	CreateQueue() Queue
}
```

This is the most important part.

It says:

> any cloud factory should know how to create a Storage and a Queue

That is why it is called **Abstract Factory**.

It is an abstraction for creating a **family of related products**.

---

### Step 4: Create concrete factories

```go
type AWSFactory struct{}
type GCPFactory struct{}
```

Each concrete factory returns one matching family.

#### AWSFactory returns:
- `AWSStorage`
- `AWSQueue`

#### GCPFactory returns:
- `GCPStorage`
- `GCPQueue`

That is the key pattern idea.

---

### Step 5: Business logic uses abstractions only

```go
func runApp(factory CloudFactory) {
	storage := factory.CreateStorage()
	queue := factory.CreateQueue()

	storage.Save("resume.pdf")
	queue.Publish("file uploaded")
}
```

This is the main point of the pattern.

`runApp()` does not know:

- `AWSFactory`
- `GCPFactory`
- `AWSStorage`
- `GCPStorage`

It only knows abstractions:

- `CloudFactory`
- `Storage`
- `Queue`

So business logic stays decoupled.

---

## 13. How to switch from AWS to GCP

For AWS:

```go
var factory CloudFactory = AWSFactory{}
```

For GCP:

```go
var factory CloudFactory = GCPFactory{}
```

Only one line changes, but the whole family changes.

### AWS gives:
- `AWSStorage`
- `AWSQueue`

### GCP gives:
- `GCPStorage`
- `GCPQueue`

That is exactly why this is Abstract Factory.

---

## 14. Expected output

### If AWS is selected

```text
Saving file to AWS S3: resume.pdf
Publishing message to AWS SQS: file uploaded
```

### If GCP is selected

```text
Saving file to GCP Cloud Storage: resume.pdf
Publishing message to GCP Pub/Sub: file uploaded
```

---

## 15. Compare with Factory Method

### Factory Method example

```go
func NewNotifier(channel string) Notifier
```

This creates one object:

- `EmailNotifier`
- `SMSNotifier`
- `PushNotifier`

So this is:

> one thing chosen by condition

---

### Abstract Factory example

```go
type CloudFactory interface {
	CreateStorage() Storage
	CreateQueue() Queue
}
```

This creates multiple related objects:

- storage
- queue

So this is:

> one family chosen first, then multiple related things are created

---

## 16. Important interview distinction

### If each factory creates only one product
It may structurally resemble Abstract Factory.

But in practice, it is usually closer to **Factory Method**.

### If each factory creates multiple related products
That is where Abstract Factory becomes meaningful.

### Best interview answer

> If each factory creates only one product, the structure may resemble Abstract Factory, but in practice it behaves more like Factory Method. Abstract Factory becomes meaningful when one factory creates multiple related products that belong to the same family.

---

## 17. Interview-ready explanation

> Abstract Factory is a creational pattern used when we need to create a family of related objects, not just one object. For example, if a service supports AWS and GCP, each provider may need matching storage, queue, and metrics clients. The factory returns related components through interfaces, which helps keep business logic decoupled from provider-specific implementations.

---

## 18. Common interview questions

### Q1. How do I distinguish Factory Method and Abstract Factory?
Ask:
- only one object?
  - Factory Method
- multiple related objects that must match?
  - Abstract Factory

### Q2. What is the easiest memory trick?
- **Factory Method** = one product
- **Abstract Factory** = product family

### Q3. What is object here?
Object means the actual created value/instance, like:

- `SMSNotifier{}`
- `AWSStorage{}`
- `AWSQueue{}`

### Q4. If only AWS exists, is it still Abstract Factory?
Usually not meaningfully. The code may still look like Abstract Factory structurally, but without multiple families like AWS and GCP, the main benefit of the pattern is mostly gone.

### Q5. If it has only one product type, is it Abstract Factory?
Usually no in practical interview terms. That is closer to Factory Method.

---

## 19. One-line recap

> Abstract Factory = create a family of related objects.

---

## 20. Memory trick

Ask yourself:

> “Do I need one matching set of multiple related components?”

If yes, think **Abstract Factory**.
