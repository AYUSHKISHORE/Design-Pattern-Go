# Creational Patterns Notes (Interview-Focused, Go)

This document starts from **Creational Pattern 1 — Factory Method (Must know)** and keeps the teaching style and explanations aligned with the session.

---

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
- dependency inversion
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

# Creational Pattern 2 — Builder (**Must know**)

## 1. Pattern Name
**Builder**

## 2. Intent

### What problem it solves
Sometimes an object has:
- many fields
- optional fields
- default values
- validation rules
- multiple valid combinations

If you try to create it using one huge constructor, code becomes ugly and error-prone.

### Why we use it
Builder helps construct a complex object **step by step** in a readable way.

It improves:
- readability
- maintainability
- safe construction
- validation before final object creation

## 3. Real-world analogy

Think of ordering a **custom burger**.

You choose:
- bread
- patty
- cheese
- sauces
- add-ons

The final burger is one object, but it is built step by step.

That is Builder.

## 4. When to use it

### Practical backend / Go use cases
- HTTP client configuration
- database connection config
- query/request objects with many optional fields
- service configuration
- batch job configuration
- SDK/client initialization
- complex domain object creation with validation

### In Go services
Builder is useful when:
- object has many optional settings
- constructor would otherwise have too many arguments
- object needs validation before use
- defaults matter

## 5. When not to use it

Do not use Builder when:
- struct has only 2–3 fields
- a plain struct literal is simpler
- constructor is already readable
- builder adds more code than value

### Important Go note
In Go, Builder is used less than in Java because Go already has:
- named struct fields
- simple constructors
- functional options pattern

So in Go interviews, it is smart to say:

> “Builder is useful, but in idiomatic Go I may also use functional options for configurable object creation.”

That sounds mature.

## 6. Go implementation

### Example: building an HTTP client config

```go
package main

import (
    "fmt"
    "time"
)

type HTTPClient struct {
    BaseURL       string
    Timeout       time.Duration
    MaxRetries    int
    EnableTracing bool
    EnableTLS     bool
}

type HTTPClientBuilder struct {
    client HTTPClient
}

func NewHTTPClientBuilder() *HTTPClientBuilder {
    return &HTTPClientBuilder{
        client: HTTPClient{
            Timeout:    5 * time.Second,
            MaxRetries: 3,
            EnableTLS:  true,
        },
    }
}

func (b *HTTPClientBuilder) SetBaseURL(url string) *HTTPClientBuilder {
    b.client.BaseURL = url
    return b
}

func (b *HTTPClientBuilder) SetTimeout(timeout time.Duration) *HTTPClientBuilder {
    b.client.Timeout = timeout
    return b
}

func (b *HTTPClientBuilder) SetMaxRetries(retries int) *HTTPClientBuilder {
    b.client.MaxRetries = retries
    return b
}

func (b *HTTPClientBuilder) EnableTracing() *HTTPClientBuilder {
    b.client.EnableTracing = true
    return b
}

func (b *HTTPClientBuilder) DisableTLS() *HTTPClientBuilder {
    b.client.EnableTLS = false
    return b
}

func (b *HTTPClientBuilder) Build() (*HTTPClient, error) {
    if b.client.BaseURL == "" {
        return nil, fmt.Errorf("base URL is required")
    }
    return &b.client, nil
}

func main() {
    client, err := NewHTTPClientBuilder().
        SetBaseURL("https://api.example.com").
        SetTimeout(10 * time.Second).
        SetMaxRetries(5).
        EnableTracing().
        Build()

    if err != nil {
        panic(err)
    }

    fmt.Printf("%+v
", *client)
}
```

## 7. Code explanation step by step

### Step 1: define the final object
```go
type HTTPClient struct {
    BaseURL       string
    Timeout       time.Duration
    MaxRetries    int
    EnableTracing bool
    EnableTLS     bool
}
```

This is the actual object we want to create.

It has:
- required fields
- optional fields
- defaults

### Step 2: create the builder
```go
type HTTPClientBuilder struct {
    client HTTPClient
}
```

The builder holds a partially constructed object.

### Step 3: initialize defaults
```go
func NewHTTPClientBuilder() *HTTPClientBuilder
```

This sets default values like:
- timeout = 5s
- retries = 3
- TLS enabled

So caller only changes what is needed.

### Step 4: chain configuration methods
Each method modifies the object and returns the builder:

```go
func (b *HTTPClientBuilder) SetTimeout(timeout time.Duration) *HTTPClientBuilder
```

This allows fluent construction:

```go
builder.SetBaseURL(...).SetTimeout(...).EnableTracing()
```

### Step 5: validate in `Build()`
```go
func (b *HTTPClientBuilder) Build() (*HTTPClient, error)
```

This is important.

The object is returned only if valid.
For example:
- `BaseURL` must not be empty

This is one major reason Builder is useful.

## 8. Pros and cons

### Benefits
- readable object construction
- avoids giant constructors
- supports defaults cleanly
- supports validation before object creation
- easier to extend with new optional fields

### Trade-offs
- more boilerplate code
- overkill for simple structs
- in Go, functional options may sometimes be more idiomatic

## 9. Interview-ready explanation

> Builder is a creational pattern used when an object has many optional fields, defaults, or validation rules. Instead of passing many constructor arguments, we build the object step by step and call `Build()` at the end. In Go, this is useful for configs or clients, although sometimes functional options are a more idiomatic alternative.

## 10. Common interview follow-up questions

### Q1. Why not use a constructor with many parameters?
Because long parameter lists become hard to read, easy to misuse, and difficult to extend.

### Q2. Why is Builder useful even when struct fields are public in Go?
Because Builder can enforce:
- defaults
- validation
- controlled construction

### Q3. What is a common Go alternative to Builder?
Functional options.

### Q4. Is Builder always needed for configs in Go?
No. For small configs, a struct literal is simpler.

## Quick recap

### In one line
Builder = **construct a complex object step by step**

### Memory trick
Ask:
> “Is object creation becoming messy because of too many options?”

If yes, think **Builder**.

---

# Creational Pattern 3 — Singleton (**Must know, but use carefully**)

## 1. Pattern Name
**Singleton**

## 2. Intent

### What problem it solves
Sometimes you want exactly **one shared instance** of a component in the application.

Examples:
- config manager
- logger
- metrics registry
- shared cache manager
- connection pool wrapper

### Why we use it
To ensure:
- only one instance exists
- all code uses the same shared object
- expensive initialization happens only once

## 3. Real-world analogy

Think of a country having **one central passport authority**.
You do not want many conflicting official passport authorities.

That is Singleton.

## 4. When to use it

### Practical backend / Go use cases
- global configuration loader
- metrics registry
- logger setup
- feature flag manager
- shared in-memory cache
- expensive one-time initialization object

### In Go systems
Usually implemented using:
- package-level variable
- `sync.Once`

## 5. When not to use it

This is very important.

Do not use Singleton when:
- dependency injection would be cleaner
- testing requires different instances
- global state creates tight coupling
- object does not actually need single-instance semantics

### Common misuse
People often use Singleton just to avoid passing dependencies.

That is bad design.

In interviews, sound balanced:

> “Singleton can be useful for one-time shared resources, but I use it carefully because it introduces global state and makes testing harder.”

That is the right answer.

## 6. Go implementation

```go
package main

import (
    "fmt"
    "sync"
)

type Config struct {
    AppName string
    Port    int
}

var (
    configInstance *Config
    once           sync.Once
)

func GetConfig() *Config {
    once.Do(func() {
        configInstance = &Config{
            AppName: "InterviewPrepApp",
            Port:    8080,
        }
    })
    return configInstance
}

func main() {
    c1 := GetConfig()
    c2 := GetConfig()

    fmt.Println(c1 == c2) // true
    fmt.Printf("%+v
", *c1)
}
```

## 7. Code explanation step by step

### Step 1: single shared variable
```go
var configInstance *Config
```

This stores the one global instance.

### Step 2: protect initialization with `sync.Once`
```go
var once sync.Once
```

This ensures initialization happens only once, even in concurrent programs.

That is very important in Go.

### Step 3: lazy initialization
```go
func GetConfig() *Config
```

When called the first time:
- config is created

Next time:
- same object is returned

So initialization is:
- lazy
- thread-safe
- one-time only

## 8. Pros and cons

### Benefits
- ensures one shared instance
- useful for expensive setup
- easy access point
- avoids duplicate initialization

### Trade-offs
- introduces global state
- hides dependencies
- harder to test and mock
- can create tight coupling
- often overused

## 9. Interview-ready explanation

> Singleton ensures that only one instance of a type exists and provides a shared access point to it. In Go, it is usually implemented with `sync.Once` for safe one-time initialization. It can be useful for shared config or registries, but I use it carefully because it introduces global state and hurts testability.

## 10. Common interview follow-up questions

### Q1. How do you implement Singleton safely in Go?
Using `sync.Once`.

### Q2. Why is Singleton often criticized?
Because it hides dependencies and introduces global state.

### Q3. When would you still use it?
For truly shared one-time resources like config loading or metrics registries.

### Q4. What is often better than Singleton?
Dependency injection.

## Quick recap

### In one line
Singleton = **make sure only one instance exists**

### Memory trick
Ask:
> “Should the whole app share exactly one instance of this?”

If yes, think **Singleton**.

---

# Creational Pattern 4 — Abstract Factory (**Good to know**)

## 1. Pattern Name
**Abstract Factory**

## 2. Intent

### What problem it solves
Sometimes you do not need to create just one object.
You need to create a **set of related objects** that are meant to work together.

For example, for one cloud provider you may need:
- storage client
- queue client
- metrics client

For another provider, you need another matching set.

### Why we use it
Abstract Factory lets us create **families of related objects** without tying code to specific concrete implementations.

## 3. Real-world analogy

Think of buying a **complete furniture set**.

If you choose:
- modern furniture set → modern chair, modern table, modern sofa
- classic furniture set → classic chair, classic table, classic sofa

You choose one factory, and it gives matching related products.

That is Abstract Factory.

## 4. When to use it

### Practical backend / Go use cases
- AWS vs GCP service clients
- SQL vs NoSQL related repositories
- environment-specific components
- plugin ecosystems
- multi-tenant provider-specific services
- test factory vs production factory

### Example
For AWS:
- `CreateStorage()`
- `CreateQueue()`
- `CreateMetrics()`

For GCP:
- `CreateStorage()`
- `CreateQueue()`
- `CreateMetrics()`

Business code uses interfaces, not provider-specific implementations.

## 5. When not to use it

Do not use it when:
- only one object is being created
- there is no real “family” of related objects
- simple factory is enough
- codebase is small

Common misuse:
People create Abstract Factory when normal Factory Method already solves the problem.

## 6. Go implementation

```go
package main

import "fmt"

type Storage interface {
    Save(file string)
}

type Queue interface {
    Publish(message string)
}

type AWSStorage struct{}

func (a AWSStorage) Save(file string) {
    fmt.Println("Saving file to AWS S3:", file)
}

type AWSQueue struct{}

func (a AWSQueue) Publish(message string) {
    fmt.Println("Publishing message to AWS SQS:", message)
}

type GCPStorage struct{}

func (g GCPStorage) Save(file string) {
    fmt.Println("Saving file to GCP Cloud Storage:", file)
}

type GCPQueue struct{}

func (g GCPQueue) Publish(message string) {
    fmt.Println("Publishing message to GCP Pub/Sub:", message)
}

type CloudFactory interface {
    CreateStorage() Storage
    CreateQueue() Queue
}

type AWSFactory struct{}

func (a AWSFactory) CreateStorage() Storage {
    return AWSStorage{}
}

func (a AWSFactory) CreateQueue() Queue {
    return AWSQueue{}
}

type GCPFactory struct{}

func (g GCPFactory) CreateStorage() Storage {
    return GCPStorage{}
}

func (g GCPFactory) CreateQueue() Queue {
    return GCPQueue{}
}

func main() {
    var factory CloudFactory = AWSFactory{}

    storage := factory.CreateStorage()
    queue := factory.CreateQueue()

    storage.Save("resume.pdf")
    queue.Publish("file uploaded")
}
```

## 7. Code explanation step by step

### Step 1: define product interfaces
```go
type Storage interface { Save(file string) }
type Queue interface { Publish(message string) }
```

These are the product types.

### Step 2: create concrete product families
AWS family:
- `AWSStorage`
- `AWSQueue`

GCP family:
- `GCPStorage`
- `GCPQueue`

Each family is internally consistent.

### Step 3: define factory interface
```go
type CloudFactory interface {
    CreateStorage() Storage
    CreateQueue() Queue
}
```

This is the abstract factory.

It says:
a cloud factory should know how to create a whole family of products.

### Step 4: implement concrete factories
- `AWSFactory`
- `GCPFactory`

Each factory returns matching related components.

## 8. Pros and cons

### Benefits
- creates related objects consistently
- decouples business logic from concrete families
- easy to switch providers/environments
- improves extensibility

### Trade-offs
- more abstractions
- can become heavy for small systems
- overkill when only one product is created

## 9. Interview-ready explanation

> Abstract Factory is a creational pattern used when we need families of related objects, not just one object. For example, if a service supports AWS and GCP, each provider may need matching storage, queue, and metrics clients. The factory returns related components through interfaces, which helps keep the business logic decoupled from provider-specific implementations.

## 10. Common interview follow-up questions

### Q1. When is Abstract Factory more appropriate than a normal Factory?
When multiple related objects need to be created together.

### Q2. Give a backend example.
Creating AWS-specific or GCP-specific sets of service clients.

### Q3. What is the downside?
It adds extra abstraction and can be too heavy for small codebases.

## Quick recap

### In one line
Abstract Factory = **create families of related objects**

### Memory trick
Ask:
> “Do I need one matching set of multiple related components?”

If yes, think **Abstract Factory**.

---

# Creational Pattern 5 — Prototype (**Rare / low priority**)

## 1. Pattern Name
**Prototype**

## 2. Intent

### What problem it solves
Sometimes creating a new object from scratch is expensive, repetitive, or inconvenient.

Instead of building a new object, you **clone an existing one**.

### Why we use it
Prototype allows object creation by copying a pre-configured instance.

## 3. Real-world analogy

Think of a **document template**.

Instead of creating a new invoice from zero every time, you duplicate a template and edit a few fields.

That is Prototype.

## 4. When to use it

### Practical use cases
- cloning config templates
- duplicating job definitions
- duplicating preconfigured workflows
- copying request templates
- creating many similar objects efficiently

### In Go
This pattern is usually simple because structs can often be copied directly.

## 5. When not to use it

Do not use it when:
- object creation is already simple
- deep copy complexity is high
- cloning causes shared mutable state bugs
- a constructor is clearer

## 6. Go implementation

```go
package main

import "fmt"

type Report struct {
    Title   string
    Content string
    Tags    []string
}

func (r *Report) Clone() *Report {
    tagsCopy := make([]string, len(r.Tags))
    copy(tagsCopy, r.Tags)

    return &Report{
        Title:   r.Title,
        Content: r.Content,
        Tags:    tagsCopy,
    }
}

func main() {
    original := &Report{
        Title:   "Monthly Report",
        Content: "Revenue details...",
        Tags:    []string{"finance", "monthly"},
    }

    cloned := original.Clone()
    cloned.Title = "Copied Report"

    fmt.Println("Original:", *original)
    fmt.Println("Clone   :", *cloned)
}
```

## 7. Code explanation step by step

### Step 1: define the object
`Report` is the object we want to duplicate.

### Step 2: create a `Clone()` method
This method creates a copy of the object.

### Step 3: handle deep copy carefully
For slices, maps, pointers, or nested objects, shallow copy can be dangerous.

That is why we copy `Tags` separately.

This is an important interview point:
- Prototype often requires careful deep copy logic.

## 8. Pros and cons

### Benefits
- fast duplication of preconfigured objects
- avoids rebuilding from scratch
- useful for template-based creation

### Trade-offs
- deep copy can be tricky
- shared references can cause bugs
- often unnecessary in Go for simple structs

## 9. Interview-ready explanation

> Prototype creates new objects by cloning an existing object instead of constructing from scratch. It is useful when objects are expensive to build or many similar objects are needed. In Go, this is often just implemented with copy logic or a `Clone()` method, but deep-copy handling must be done carefully.

## 10. Common interview follow-up questions

### Q1. What is the biggest risk in Prototype?
Incorrect shallow copying of nested mutable fields.

### Q2. Is Prototype common in Go?
Not very common as a named pattern, because simple copying often solves it.

### Q3. Give a real example.
Cloning a template job config or pre-filled request object.

## Quick recap of all Creational Patterns

### Creational summary
- **Factory Method** = create the right object
- **Builder** = build complex object step by step
- **Singleton** = ensure only one instance exists
- **Abstract Factory** = create families of related objects
- **Prototype** = clone existing object

### Memory ladder
- One object chosen by condition → **Factory Method**
- One complex object assembled step by step → **Builder**
- One shared instance only → **Singleton**
- Many related matching objects → **Abstract Factory**
- Copy existing object → **Prototype**

---

# Questions asked during the session

## 1. Why is Singleton often criticized?

Because **Singleton usually behaves like a global variable**, and that creates 2 big problems:

### 1. It hides dependencies
Suppose a service uses `GetLogger()` internally.

Then from outside, it looks like the service has no dependency.
But actually it depends on a logger.

That is bad because:
- dependency is not visible in constructor/function signature
- harder to understand what the code needs
- harder to replace in tests

#### Bad style
```go
type UserService struct{}

func (s *UserService) CreateUser(name string) {
    logger := GetLogger()
    logger.Log("creating user")
}
```

Here `UserService` secretly depends on logger.

#### Better style
```go
type Logger interface {
    Log(msg string)
}

type UserService struct {
    logger Logger
}

func NewUserService(logger Logger) *UserService {
    return &UserService{logger: logger}
}
```

Now dependency is explicit.

### 2. It introduces global state
A Singleton is shared by the whole app.

So if one part changes it, other parts are affected too.

That can cause:
- unpredictable behavior
- test pollution
- concurrency issues
- hidden coupling

#### Example
If your singleton config is mutable, one test may change it and break another test.

### Easy interview line

> Singleton is often criticized because it hides dependencies behind global access and introduces shared global state, which makes code harder to test, reason about, and maintain.

### In one simple sentence
Singleton is criticized because it makes code **secretly dependent on global shared objects**.

---

## 2. How are Factory Method and Abstract Factory different?

You likely mean **Factory Method vs Abstract Factory**.

They are related, but the difference is simple:

### Core difference
#### Factory Method
Creates **one product**

#### Abstract Factory
Creates **a family of related products**

### Easy way to remember
#### Factory Method
“Give me **one** object of the right type.”

#### Abstract Factory
“Give me a **matching set** of related objects.”

### Example in backend terms
#### Factory Method
Suppose you only want to create a **Notifier**.

Depending on input, return:
- `EmailNotifier`
- `SMSNotifier`
- `PushNotifier`

That is **Factory Method**.

#### Abstract Factory
Suppose your app supports **AWS** and **GCP**.

For each provider, you need a matching set of objects:

##### AWS factory creates:
- `AWSStorage`
- `AWSQueue`
- `AWSMetrics`

##### GCP factory creates:
- `GCPStorage`
- `GCPQueue`
- `GCPMetrics`

That is **Abstract Factory**.

### Visual idea
#### Factory Method
One factory → one object

```text
NewNotifier("sms") -> SMSNotifier
```

#### Abstract Factory
One factory → many related objects

```text
AWSFactory ->
   CreateStorage() -> AWSStorage
   CreateQueue()   -> AWSQueue
   CreateMetrics() -> AWSMetrics
```

### In simple interview language

> Factory Method is used when we need to create one object based on some condition.
> Abstract Factory is used when we need to create a family of related objects that should work together.

### Go example mindset
#### Factory Method
```go
func NewNotifier(channel string) Notifier
```

#### Abstract Factory
```go
type CloudFactory interface {
    CreateStorage() Storage
    CreateQueue() Queue
    CreateMetrics() Metrics
}
```

### Real difference in usage
#### Use Factory Method when
- only one thing needs to be created
- choice depends on config/input
- creation logic should be centralized

#### Use Abstract Factory when
- multiple related components must be created together
- those components belong to one provider/family
- you want consistency across the whole set

### One-line memory trick
**Factory Method = one product**
**Abstract Factory = product family**

### Very short answer for interview

> Factory Method creates a single object through a common interface, while Abstract Factory creates a family of related objects. For example, creating one notifier is Factory Method, but creating storage, queue, and metrics clients for AWS or GCP is Abstract Factory.

---

## 3. Dependency Injection comes under which pattern?

**Dependency Injection is not one of the GoF design patterns.**

It is a **design principle / technique**, not a classic creational, structural, or behavioral pattern.

### Where it is usually associated
It is most closely related to **Creational design**, because it is about:
- how dependencies are provided
- how objects get the things they need
- reducing tight coupling during object creation/wiring

### Easy understanding
Instead of a class/service creating its own dependency:

```go
service := UserService{}
service.repo = NewMySQLRepo()
```

you **inject** the dependency from outside:

```go
repo := NewMySQLRepo()
service := NewUserService(repo)
```

So DI says:

> “Don’t create your dependency inside the object. Pass it from outside.”

### Why it matters
Dependency Injection helps with:
- decoupling
- testing
- maintainability
- replacing implementations easily

### Relation with patterns
It is often used together with these patterns:

#### 1. Factory Method
A factory may create dependencies and inject them.

#### 2. Abstract Factory
A family of objects can be created and then injected.

#### 3. Strategy
You inject one strategy implementation into a service.

#### 4. Decorator
You inject wrapped dependencies.

#### 5. Singleton
Sometimes singleton instances are injected, though this should be done carefully.

### Interview-ready answer

> Dependency Injection is not a Gang of Four design pattern. It is a design principle or technique, usually associated with creational design because it concerns how objects receive their dependencies. It is commonly used with patterns like Factory, Strategy, and Decorator to improve decoupling and testability.

### One-line memory trick
**Dependency Injection is not a pattern category — it is a way of wiring dependencies cleanly.**
