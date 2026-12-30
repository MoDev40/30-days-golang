# 30 Days of Go

A practical learning repository for Go. Each day has a short lesson, exercises, and runnable Go code.

## Lessons

| Lesson | Topic | Files |
| --- | --- | --- |
| [Day 1](./day-01/README.MD) | Variables and basic types | [main.go](./day-01/main.go) |
| [Day 2](./day-02/README.md) | Exercises: conversion, BMI, and swapping | [main.go](./day-02/main.go) |
| [Day 3](./day-03/README.md) | Control flow, loops, and switch | [main.go](./day-03/main.go) |
| [Go Tour: Basics](./go-tour/basics/README.md) | Packages, functions, variables, and types | [main.go](./go-tour/basics/main.go) |

## Getting started

Install Go, then run any lesson from its directory:

```bash
cd day-01
go run .
```

## Repository structure

```text
30-days-golang/
├── day-n/
│   ├── README.md
│   ├── go.mod
│   └── main.go
└── go-tour/
    └── basics/
        ├── README.md
        ├── go.mod
        └── main.go
```

## Formatting verbs

`fmt.Printf` is used to format output. `go vet` warns about mismatched formatting verbs.

```go
fmt.Printf("%v x %v = %v\n", 7, 3, 21) // 7 x 3 = 21
fmt.Printf("%d x %d = %d\n", 7, 3, 21) // 7 x 3 = 21
fmt.Printf("%d\n", "seven") // %!d(string=seven)
```

| Verb | Use for | Example output |
| --- | --- | --- |
| `%d` | Integers | `42` |
| `%f`, `%.2f` | Decimals | `7.500000`, `7.50` |
| `%s` | Strings | `Pizza` |
| `%t` | Booleans | `true` |
| `%v` | Any value | Default format |
| `%T` | A value's type | `int` |

## References

- [Go documentation](https://go.dev/doc/)
- [Go Tour](https://go.dev/tour/)
- [Go by Example](https://gobyexample.com/)
- [Official Go website](https://go.dev/)
- [Go learning playlist](https://www.youtube.com/playlist?list=PLui3EUkuMTPhxPWqrrIvr5ckMepIbMilJ)
