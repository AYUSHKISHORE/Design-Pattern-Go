# Builder Pattern in Go

This README explains the **Builder Design Pattern** in a simple, interview-focused way using **Go (Golang)**.

---

## 1. Pattern Name

**Builder**

---

## 2. What problem does Builder solve?

Sometimes an object has:

- many fields
- optional fields
- default values
- validation rules
- multiple valid combinations

If we try to create such an object using one huge constructor, the code becomes:

- hard to read
- hard to maintain
- easy to misuse
- difficult to extend

Builder solves this by constructing the object **step by step**.

---

## 3. Simple definition

> Builder is a creational design pattern used to construct a complex object step by step.

---

## 4. Real-world analogy

Think of ordering a **custom burger**.

You choose:

- bread
- patty
- cheese
- sauce
- add-ons

The final burger is one object, but it is built in steps.

That is the Builder idea.

---

## 5. When should we use Builder?

Use Builder when:

- an object has many optional fields
- constructor parameters are becoming too many
- defaults need to be set cleanly
- validation is needed before object creation
- object creation is becoming messy

### Common backend examples

- HTTP client configuration
- database connection config
- service config
- SDK/client initialization
- request/query objects with many optional fields
- batch job configuration

---

## 6. When should we NOT use Builder?

Do not use Builder when:

- the struct has only 2–3 fields
- a normal struct literal is simpler
- a constructor is already readable
- Builder adds more code than value

### Important Go note

In Go, Builder is used less than in Java because Go already has:

- struct literals
- simple constructors
- functional options pattern

So in interviews, a strong answer is:

> Builder is useful for complex object construction, but in idiomatic Go, functional options are also a common alternative.

---

## 7. Go Example

### Problem
We want to create an `HTTPClient` object.

It has:

- required field: `BaseURL`
- optional fields: `Timeout`, `MaxRetries`, `EnableTracing`, `EnableTLS`
- default values
- validation

Without Builder, the constructor can become ugly.

### Code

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

	fmt.Printf("%+v\n", *client)
}
```

---

## 8. Step-by-step explanation

### Step 1: Define the final object

```go
type HTTPClient struct {
	BaseURL       string
	Timeout       time.Duration
	MaxRetries    int
	EnableTracing bool
	EnableTLS     bool
}
```

This is the actual object we want to build.

It contains:

- required fields
- optional fields
- fields with default values

---

### Step 2: Create the builder

```go
type HTTPClientBuilder struct {
	client HTTPClient
}
```

The builder stores the object while it is being constructed.

So this is a **partially built object holder**.

---

### Step 3: Set default values

```go
func NewHTTPClientBuilder() *HTTPClientBuilder {
	return &HTTPClientBuilder{
		client: HTTPClient{
			Timeout:    5 * time.Second,
			MaxRetries: 3,
			EnableTLS:  true,
		},
	}
}
```

This gives safe defaults.

So the caller does not need to set every field manually.

---

### Step 4: Add chainable methods

Example:

```go
func (b *HTTPClientBuilder) SetTimeout(timeout time.Duration) *HTTPClientBuilder {
	b.client.Timeout = timeout
	return b
}
```

Because the method returns `*HTTPClientBuilder`, we can chain calls:

```go
NewHTTPClientBuilder().
	SetBaseURL("https://api.example.com").
	SetTimeout(10 * time.Second).
	SetMaxRetries(5).
	EnableTracing().
	Build()
```

This makes object creation readable.

---

### Step 5: Validate in `Build()`

```go
func (b *HTTPClientBuilder) Build() (*HTTPClient, error) {
	if b.client.BaseURL == "" {
		return nil, fmt.Errorf("base URL is required")
	}
	return &b.client, nil
}
```

This is very important.

The final object is returned only if it is valid.

This is one of the biggest reasons Builder is useful.

---

## 9. Why Builder is useful

Builder helps with:

- readability
- cleaner object creation
- support for defaults
- validation before object creation
- easier extension with new optional fields

Instead of passing many constructor parameters, we build the object step by step.

---

## 10. Pros and Cons

### Pros

- readable construction
- avoids huge constructors
- supports defaults cleanly
- supports validation before final creation
- easy to extend later

### Cons

- adds boilerplate code
- can be overkill for simple structs
- in Go, functional options may sometimes be more idiomatic

---

## 11. Builder vs Constructor

### Constructor style

```go
client := NewHTTPClient("https://api.example.com", 10*time.Second, 5, true, true)
```

Problem:

- hard to remember argument order
- less readable
- easy to pass wrong values

### Builder style

```go
client, err := NewHTTPClientBuilder().
	SetBaseURL("https://api.example.com").
	SetTimeout(10 * time.Second).
	SetMaxRetries(5).
	EnableTracing().
	Build()
```

Better because:

- more readable
- clearer intent
- easier to extend

---

## 12. Builder vs Functional Options

In Go, Builder is not always the first choice.

A common Go alternative is **Functional Options**.

### Builder
- build object step by step
- good for readable chained construction
- good when validation happens at the end

### Functional Options
- more idiomatic in many Go projects
- useful for configurable constructors
- often cleaner in production Go libraries

### Interview-safe answer

> Builder is useful for complex object creation, but in idiomatic Go, functional options are often preferred for configurable constructors.

---

## 13. Builder vs “Build on the Product Itself”

A common question is:

> Why do we need `HTTPClientBuilder`?  
> Can we not put `Build()` directly on `HTTPClient` itself?

Example idea:

```go
func (c *HTTPClient) Build() (*HTTPClient, error) {
	if c.BaseURL == "" {
		return nil, fmt.Errorf("base URL is required")
	}
	return c, nil
}
```

### Is that possible?

Yes, it is possible.

In Go, this simpler style can work fine.

In that design, the same `HTTPClient` is:

- the object being configured
- the final object being used

So functionally, it works.

---

### Then why use `HTTPClientBuilder`?

Because a separate builder gives better separation between:

- construction phase
- final usable object

That makes the design more explicit.

#### With `HTTPClientBuilder`
- `HTTPClientBuilder` = builder
- `HTTPClient` = final product

#### With `Build()` on `HTTPClient`
- `HTTPClient` = object under construction
- `HTTPClient` = final product

So the same object is doing both jobs.

---

### 1. Clearer construction flow

When someone sees:

```go
NewHTTPClientBuilder()
```

they immediately understand:

> this object is still being constructed

That makes the intent very clear.

---

### 2. Safer finalization

A separate builder makes it easier to say:

> only after `Build()` succeeds, the final object should be considered valid and ready to use

This is helpful when the object has required fields or validation rules.

---

### 3. Better pattern purity

Classic Builder pattern usually has:

- **Builder**
- **Product**

That means the builder is separate from the final object.

So if the goal is to teach or demonstrate Builder pattern properly, `HTTPClientBuilder` is clearer.

---

### So is `Build()` on `HTTPClient` still Builder?

It is **builder-like**, but it is not the **classic / textbook Builder pattern** in the cleanest form.

Why?

Because there is no separate builder object.

The same `HTTPClient` is both:

- being built
- acting like the builder

So the safest explanation is:

> Putting `Build()` on `HTTPClient` is a valid simpler design in Go, but using a separate `HTTPClientBuilder` is a clearer and more textbook implementation of the Builder pattern.

---

### Interview-ready answer

> Yes, we can put `Build()` on `HTTPClient` itself, and that can work in Go. But a separate `HTTPClientBuilder` is clearer because classic Builder pattern usually separates the Builder from the final Product. This gives better pattern clarity, safer construction flow, and cleaner teaching value.

---

## 14. Interview-ready explanation

> Builder is a creational design pattern used when an object has many optional fields, defaults, or validation rules. Instead of using a large constructor with many parameters, we create the object step by step using a builder and call `Build()` at the end. This improves readability, maintainability, and controlled object creation.

---

## 15. Common interview questions

### Q1. Why not just use a constructor with many parameters?
Because long parameter lists are hard to read, easy to misuse, and difficult to extend.

### Q2. Why is Builder useful even if struct fields are public in Go?
Because Builder can enforce:

- defaults
- validation
- controlled construction

### Q3. What is a common alternative to Builder in Go?
**Functional Options**

### Q4. Is Builder always needed in Go?
No. For small structs, a struct literal or simple constructor is better.

---

## 16. One-line recap

> Builder = construct a complex object step by step.

---

## 17. Memory trick

Ask yourself:

> “Is object creation becoming messy because there are too many options?”

If yes, think **Builder**.
