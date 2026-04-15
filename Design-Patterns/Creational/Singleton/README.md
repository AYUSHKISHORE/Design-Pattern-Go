# Singleton Pattern in Go

This README explains the **Singleton Design Pattern** in a simple, interview-focused way using **Go (Golang)**.

It also covers:

- **lazy initialization**
- **eager initialization**
- when to use Singleton
- when to avoid it
- interview-ready explanations

---

## 1. Pattern Name

**Singleton**

---

## 2. What problem does Singleton solve?

Sometimes an application should have **exactly one shared instance** of a component.

Examples:

- config manager
- logger
- metrics registry
- feature flag manager
- shared cache manager
- expensive one-time initialization object

If multiple instances are created, it can cause:

- inconsistent state
- duplicate setup
- wasted resources
- conflicting behavior

Singleton solves this by ensuring:

- only one instance exists
- everyone uses the same shared object

---

## 3. Simple definition

> Singleton is a creational design pattern that ensures a class or type has only one instance and provides a global access point to it.

---

## 4. Real-world analogy

Think of a country having **one central passport authority**.

You do not want many competing official passport authorities.

That is the Singleton idea:

- one official instance
- shared access to that one instance

---

## 5. When should we use Singleton?

Use Singleton when:

- exactly one shared instance is needed
- initialization is expensive
- shared global coordination is required
- duplicate creation would be harmful or wasteful

### Common backend examples

- global configuration loader
- logger setup
- metrics registry
- shared in-memory cache
- feature flag registry
- one-time setup manager

---

## 6. When should we NOT use Singleton?

Do not use Singleton when:

- dependency injection would be cleaner
- tests need separate instances
- global state makes code tightly coupled
- the object does not truly need single-instance semantics

### Important caution

Singleton is often overused.

Sometimes people use it just to avoid passing dependencies.

That is usually bad design.

A strong interview answer is:

> Singleton can be useful for truly shared one-time resources, but I use it carefully because it introduces global state and can make testing harder.

---

## 7. Lazy vs Eager Initialization

Singleton can be created in two main ways:

### 1. Eager Initialization
The object is created **immediately**, before it is actually used.

### 2. Lazy Initialization
The object is created **only when it is needed for the first time**.

---

## 8. What is Eager Initialization?

Eager initialization means:

> create the object upfront, in advance

### Example idea

```go
var configInstance = &Config{
	AppName: "InterviewPrepApp",
	Port: 8080,
}
```

Here, the object is created immediately when the package/program is initialized.

Even if no one uses it later, it is already created.

### Why use eager initialization?

- simpler code
- no delayed creation logic
- object is ready immediately

### Downside

If the object is expensive and never used, that work is wasted.

---

## 9. What is Lazy Initialization?

Lazy initialization means:

> create the object only when it is needed for the first time

### Example idea

```go
var configInstance *Config

func GetConfig() *Config {
	if configInstance == nil {
		configInstance = &Config{
			AppName: "InterviewPrepApp",
			Port: 8080,
		}
	}
	return configInstance
}
```

Here, the object is not created at startup.

It is created only when `GetConfig()` is called for the first time.

### Why use lazy initialization?

- saves startup time
- avoids unnecessary work
- useful when object creation is expensive

### Downside

The simple `if configInstance == nil` version is **not safe** in concurrent programs.

That is why in Go we usually use `sync.Once`.

---

## 10. Eager Initialization Example in Go

```go
package main

import "fmt"

type Config struct {
	AppName string
	Port    int
}

var configInstance = &Config{
	AppName: "InterviewPrepApp",
	Port:    8080,
}

func GetConfig() *Config {
	return configInstance
}

func main() {
	c1 := GetConfig()
	c2 := GetConfig()

	fmt.Println(c1 == c2) // true
	fmt.Printf("%+v\n", *c1)
}
```

### Why this is eager

Because this object:

```go
var configInstance = &Config{
	AppName: "InterviewPrepApp",
	Port:    8080,
}
```

is created immediately.

It does not wait for `GetConfig()` to be called.

---

## 11. Lazy Initialization Example in Go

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
	fmt.Printf("%+v\n", *c1)
}
```

### Why this is lazy

Because at the beginning:

```go
var configInstance *Config
```

only a nil pointer exists.

The real object is created only inside:

```go
once.Do(func() {
	configInstance = &Config{
		AppName: "InterviewPrepApp",
		Port:    8080,
	}
})
```

That code runs only on the **first call** to `GetConfig()`.

So this is:

- lazy
- thread-safe
- created only once

---

## 12. Why `sync.Once` is important

In concurrent programs, many goroutines might call `GetConfig()` at the same time.

A simple lazy version like this is unsafe:

```go
if configInstance == nil {
	configInstance = &Config{...}
}
```

Because two goroutines might both see `nil` and create two objects.

`sync.Once` solves that.

### Meaning of `once.Do(...)`

- run this code only once
- even if many goroutines call it
- safe in concurrent programs

That is why `sync.Once` is the standard Go approach for lazy Singleton.

---

## 13. Step-by-step explanation of lazy Singleton

### Step 1: Declare one shared variable

```go
var configInstance *Config
```

This will hold the one Singleton instance.

Initially, it is `nil`.

---

### Step 2: Add `sync.Once`

```go
var once sync.Once
```

This ensures the initialization code runs only one time.

---

### Step 3: Create inside `GetConfig()`

```go
func GetConfig() *Config {
	once.Do(func() {
		configInstance = &Config{
			AppName: "InterviewPrepApp",
			Port:    8080,
		}
	})
	return configInstance
}
```

So:

- before first call → object does not exist
- first call → object is created
- later calls → same object is returned

That is lazy initialization.

---

## 14. Lazy vs Eager Comparison

| Feature | Eager Initialization | Lazy Initialization |
|---|---|---|
| When object is created | Immediately | On first use |
| Startup cost | Higher | Lower |
| Unused object cost | Wasted if never used | Avoided |
| Complexity | Simpler | Slightly more complex |
| Concurrency concerns | Less | Must be handled carefully |
| Common Go safe way | Direct var initialization | `sync.Once` |

---

## 15. Why Singleton is useful

Singleton helps when:

- only one shared instance is needed
- one-time setup should happen only once
- global coordination is needed
- duplicate setup is wasteful or dangerous

---

## 16. Why Singleton is criticized

Singleton is often criticized because:

### 1. It hides dependencies
A function may call `GetConfig()` or `GetLogger()` internally, but the dependency is not visible in the constructor or function parameters.

That makes code harder to understand and test.

### 2. It introduces global state
A shared global instance can create:

- hidden coupling
- test pollution
- concurrency issues
- surprising side effects

### Easy interview line

> Singleton is often criticized because it introduces global state and hides dependencies, making code harder to test and maintain.

---

## 17. Pros and Cons

### Pros

- ensures exactly one instance
- useful for shared resources
- avoids repeated initialization
- easy shared access
- good for expensive one-time setup

### Cons

- introduces global state
- hides dependencies
- makes testing harder
- can create tight coupling
- often overused

---

## 18. Singleton vs Dependency Injection

Singleton and Dependency Injection are not the same.

### Singleton
- ensures one shared instance
- usually accessed globally

### Dependency Injection
- passes dependency from outside
- makes dependency explicit

In many cases, **Dependency Injection is cleaner** than Singleton.

Interview-safe answer:

> Singleton is useful for truly shared resources, but when possible, I prefer dependency injection because it keeps dependencies explicit and improves testability.

---

## 19. Interview-ready explanation

> Singleton is a creational pattern that ensures only one instance of a type exists and provides shared access to it. In Go, lazy Singleton is commonly implemented with `sync.Once` so initialization happens only once in a thread-safe way. It is useful for shared resources like config or metrics registries, but it should be used carefully because it introduces global state and can hurt testability.

---

## 20. Common interview questions

### Q1. How do you implement Singleton safely in Go?
Using `sync.Once`.

### Q2. What is the difference between lazy and eager initialization?
Eager creates the object upfront, while lazy creates it only on first use.

### Q3. Why is Singleton often criticized?
Because it hides dependencies and introduces global state.

### Q4. What is often better than Singleton?
Dependency Injection, when shared global access is not actually needed.

---

## 21. One-line recap

> Singleton = make sure only one instance exists.

---

## 22. Memory trick

Ask yourself:

> “Should the whole application share exactly one instance of this?”

If yes, think **Singleton**.

And then ask:

> “Should I create it now, or only when needed?”

- create now → **eager**
- create later → **lazy**
