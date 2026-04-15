# Prototype Pattern in Go

This README explains the **Prototype Design Pattern** in a simple, interview-focused way using **Go (Golang)**.

It also includes:

- what Prototype is
- when to use it
- a full Go example
- **deep copy vs shallow copy**
- how to identify whether a copy is shallow or deep
- interview-ready answers

---

## 1. Pattern Name

**Prototype**

---

## 2. What problem does Prototype solve?

Sometimes creating a new object from scratch is:

- expensive
- repetitive
- inconvenient
- error-prone

Instead of building a new object every time, we can **copy an existing object** and then modify the copy.

That is the Prototype idea.

---

## 3. Simple definition

> Prototype is a creational design pattern where new objects are created by cloning an existing object instead of constructing them from scratch.

---

## 4. Real-world analogy

Think of a **document template**.

Instead of creating a new invoice from zero every time, you duplicate a template and edit a few fields.

That is Prototype.

---

## 5. When should we use Prototype?

Use Prototype when:

- object creation is expensive
- many similar objects are needed
- you already have a preconfigured object
- copying is easier than rebuilding

### Common backend examples

- cloning config templates
- duplicating job definitions
- copying preconfigured workflows
- copying request templates
- creating many similar objects efficiently

---

## 6. When should we NOT use Prototype?

Do not use Prototype when:

- object creation is already simple
- cloning logic is more complex than construction
- deep copy requirements are tricky
- shared nested state can cause bugs
- a normal constructor is clearer

### Important Go note

In Go, Prototype is often simple because structs can often be copied directly.

But if the struct contains:

- slices
- maps
- pointers
- nested mutable objects

then you must be careful, because a simple copy may not be enough.

---

## 7. Core idea of Prototype

Instead of this:

```go
newObj := Report{
	Title:   "Monthly Report",
	Content: "Revenue details...",
	Tags:    []string{"finance", "monthly"},
}
```

we do this:

```go
cloned := original.Clone()
```

So the new object comes from an existing object.

That is the Prototype pattern.

---

## 8. Full Go Example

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

---

## 9. Code explanation step by step

### Step 1: Define the object

```go
type Report struct {
	Title   string
	Content string
	Tags    []string
}
```

This is the object we want to duplicate.

---

### Step 2: Add a `Clone()` method

```go
func (r *Report) Clone() *Report
```

This method creates and returns a copy of the object.

That is the core of Prototype.

---

### Step 3: Handle nested data carefully

```go
tagsCopy := make([]string, len(r.Tags))
copy(tagsCopy, r.Tags)
```

This creates a **new slice** and copies the values into it.

This is important because `Tags` is a slice, and slices are reference-like.

If we do not copy it properly, the original and clone may accidentally share nested data.

---

### Step 4: Return a cloned object

```go
return &Report{
	Title:   r.Title,
	Content: r.Content,
	Tags:    tagsCopy,
}
```

Now the clone has:

- copied top-level fields
- separately copied nested slice data

So the clone is independent.

---

## 10. Why Prototype is useful

Prototype helps because:

- copying can be faster than rebuilding
- preconfigured templates can be reused
- repeated object creation becomes easier
- code becomes cleaner when many similar objects are needed

---

## 11. What is shallow copy?

A **shallow copy** copies the outer object, but inner referenced data may still be shared.

### Easy real-life example

Suppose you have a bag with:

- one notebook
- one pencil box

### Shallow copy
You make a new bag, but both bags still use the same pencil box.

So if one person changes the pencil box, the other sees it too.

---

## 12. What is deep copy?

A **deep copy** copies the outer object and also copies nested referenced data, so the new object is fully independent.

### Easy real-life example

You make a new bag, and also make a separate pencil box copy.

Now both bags are independent.

---

## 13. Very simple difference

### Shallow copy
- outer object copied
- inner referenced data may still be shared

### Deep copy
- outer object copied
- inner referenced data also copied separately

---

## 14. Why this matters in Go

This mostly matters when an object contains:

- slices
- maps
- pointers
- nested objects containing these

Because those may refer to shared memory.

For simple value fields like:

- `int`
- `float`
- `bool`
- `string`

normal copy is usually fine.

---

## 15. Shallow copy example in Go

```go
package main

import "fmt"

type Report struct {
	Title string
	Tags  []string
}

func main() {
	r1 := Report{
		Title: "Monthly Report",
		Tags:  []string{"finance", "monthly"},
	}

	// Shallow copy of struct
	r2 := r1

	// Change nested slice in copied object
	r2.Tags[0] = "sales"

	fmt.Println("r1:", r1)
	fmt.Println("r2:", r2)
}
```

### Output

```text
r1: {Monthly Report [sales monthly]}
r2: {Monthly Report [sales monthly]}
```

### Why?

Because:

```go
r2 := r1
```

copied the struct, but the slice inside still points to the same underlying array.

So changing `r2.Tags[0]` also changes `r1.Tags[0]`.

That is shallow-copy behavior.

---

## 16. Deep copy example in Go

```go
package main

import "fmt"

type Report struct {
	Title string
	Tags  []string
}

func (r *Report) Clone() *Report {
	tagsCopy := make([]string, len(r.Tags))
	copy(tagsCopy, r.Tags)

	return &Report{
		Title: r.Title,
		Tags:  tagsCopy,
	}
}

func main() {
	r1 := &Report{
		Title: "Monthly Report",
		Tags:  []string{"finance", "monthly"},
	}

	r2 := r1.Clone()

	r2.Tags[0] = "sales"

	fmt.Println("r1:", *r1)
	fmt.Println("r2:", *r2)
}
```

### Output

```text
r1: {Monthly Report [finance monthly]}
r2: {Monthly Report [sales monthly]}
```

### Why?

Because in `Clone()`:

```go
tagsCopy := make([]string, len(r.Tags))
copy(tagsCopy, r.Tags)
```

we created a new slice with new underlying storage.

So `r1.Tags` and `r2.Tags` are now separate.

That is deep copy.

---

## 17. Pointer example intuition

Suppose:

```go
type User struct {
	Name string
	Age  *int
}
```

If copied normally, both users may point to the same `Age`.

That means changing one may affect the other.

For a deep copy, you would create a new `int` and copy the value into it.

---

## 18. How do I identify whether a copy is shallow or deep?

Yes — there is a very good trick.

### Main trick

Ask:

> Does the copied object contain anything that points to some other memory?

If **no**, normal copy is usually safe and behaves like deep enough for practical use.

If **yes**, then it is often shallow copy unless you manually copy the inner data too.

---

## 19. Golden rule

### Usually safe value types
These are copied by value:

- `int`
- `float`
- `bool`
- `string`
- arrays
- structs containing only value fields

These usually behave like independent copies.

### Usually dangerous reference-like things
These often lead to shallow-copy behavior:

- slices
- maps
- pointers
- channels
- functions
- interfaces holding pointer/reference-based values
- structs containing any of these

If your struct has these, be alert.

---

## 20. Best identification trick

Look at the fields.

### Example 1

```go
type A struct {
	Name string
	Age  int
}
```

If you do:

```go
a2 := a1
```

this is usually fine, because fields are just plain values.

---

### Example 2

```go
type B struct {
	Name string
	Tags []string
}
```

If you do:

```go
b2 := b1
```

be careful.

Why?

Because `Tags` is a slice, and a slice internally points to underlying array memory.

So copying `b1` to `b2` copies the slice header, not a brand-new independent underlying array.

That is the shallow-copy warning sign.

---

## 21. Super easy test

Ask yourself:

> If I change nested data in the copy, will the original also change?

- If **yes** → shallow copy behavior
- If **no** → deep copy behavior

---

## 22. Quick mental checklist

When you see copy like:

```go
copyObj := original
```

check:

### 1. Does the type contain only plain values?
- yes → probably okay
- no → go to step 2

### 2. Does it contain slice/map/pointer?
- yes → probably shallow copy
- no → probably safe

### 3. Was nested data manually recreated?

Like this:

```go
newSlice := make([]string, len(oldSlice))
copy(newSlice, oldSlice)
```

or for pointers:

```go
newValue := *oldPtr
newPtr := &newValue
```

If yes, then deep copy is being done for that nested part.

---

## 23. Shortcut sentence

> Assignment alone is usually shallow for nested reference-like fields. Manual cloning of inner fields is what makes it deep.

---

## 24. Why deep copy matters in Prototype

Prototype is often easy for simple structs.

But the moment the object contains:

- slices
- maps
- pointers
- nested mutable fields

deep copy becomes very important.

Otherwise, the clone and original may accidentally share internal state.

That defeats the purpose of a proper independent clone.

This is one of the most important interview points in Prototype.

---

## 25. Pros and Cons

### Pros

- fast duplication of preconfigured objects
- avoids rebuilding from scratch
- useful for template-based creation
- clean when many similar objects are needed

### Cons

- deep copy can be tricky
- shared nested references can cause bugs
- may be unnecessary for simple objects
- copy logic may become complex

---

## 26. Interview-ready explanation

> Prototype is a creational pattern where new objects are created by cloning an existing object instead of constructing from scratch. It is useful when objects are expensive to create or when many similar objects are needed. In Go, Prototype is often implemented with a `Clone()` method, but deep copy handling is very important for slices, maps, pointers, and other nested mutable fields.

---

## 27. Common interview questions

### Q1. What is the biggest risk in Prototype?
Incorrect shallow copying of nested mutable fields.

### Q2. Is Prototype common in Go?
Not very common as a named pattern, because simple copying often solves small cases.

### Q3. Give a real example.
Cloning a template job config or pre-filled request object.

### Q4. What is the difference between shallow and deep copy?
Shallow copy may share nested referenced data, while deep copy duplicates nested data so the copy is fully independent.

### Q5. How do I quickly identify shallow vs deep copy?
Check whether the type contains slices, maps, pointers, or other reference-like fields. If yes, simple assignment is usually shallow unless inner data is manually copied.

---

## 28. One-line recap

> Prototype = create a new object by cloning an existing object.

---

## 29. Memory tricks

### Prototype
> Copy existing object instead of building from scratch.

### Shallow copy
> copied outside, shared inside

### Deep copy
> copied outside, copied inside too
