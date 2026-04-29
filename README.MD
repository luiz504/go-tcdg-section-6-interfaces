
# [Section 6 | Go: The Complete Developer's Guide](https://www.udemy.com/course/go-the-complete-developers-guide/)

This project was made to explore interfaces in Go.

## Dev Notes: JS/TS → Go

**Impressions:**:
//bot.go

* One of the usages is abstraction or arguments, to enable reuse of code.
* Interfaces here is like the `interface` keyword in JS/TS, if any type implements the interface needs,
it can be represented by the interface.
* The `interfaces types` are abstractions and them we cant creates values of them, we can only use them as arguments.
* Interface are **not** generic types.
* Interfaces are `implicit`, the compiler will care of checking if the argument provided satisfies the interface.
  * Kinda good for the boilerplate stuff but with big interfaces we have to flex and satisfy all the requirements.
* Interfaces are a contract, to help us manage types.
  * It doesn't care with the implementation, it only cares with the types requirements.
* Apparently reading the interface may be challenging, going to check some official
popular libraries to see how they implement interfaces, and the differences from JS/TS.

// http.go

* **Complexity of the `http` Package:** The standard library's `http` package is surprisingly deep. It relies heavily on composition, where structs satisfy various interfaces and often contain nested interface types.
* **The `Reader` Interface Pattern:** The data flow in the `Read` function feels unintuitive coming from JS/TS. Instead of returning a data buffer directly, you must pass an existing slice into the function for it to populate.
* Interesting the `Read` implementation fill the slice till it is full, if we don't create a slice with available space, it will return an early.
* The ui.Copy implementation seems crazy those ifs with crazy assignments syntax.

---

### Contextual Refinements

To clarify the "why" behind your observations, here are two key Go concepts that explain these design choices:

#### 1. Interface Composition

Go doesn't use traditional class inheritance. Instead, it uses **interface embedding**. When you see "nested" interfaces, it's often to allow a type to satisfy multiple small, focused interfaces (like `ReadCloser`, which is just a `Reader` and a `Closer` combined).

#### 2. Why `Read([]byte)` instead of `Read() []byte`?

In JS, you might expect `buffer = stream.read()`. In Go, the `Read(p []byte)` signature is designed for **memory efficiency**.

* **Pre-allocation:** By passing a slice into `Read`, the caller controls the memory.
* **Optimization:** You can reuse the same buffer multiple times in a loop, preventing the Garbage Collector from having to clean up thousands of small objects created by multiple return values.
