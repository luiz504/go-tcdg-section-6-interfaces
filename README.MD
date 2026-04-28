
# [Section 6 | Go: The Complete Developer's Guide](https://www.udemy.com/course/go-the-complete-developers-guide/)

This project was made to explore interfaces in Go.

## Dev Notes: JS/TS → Go

**Impressions:**:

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
