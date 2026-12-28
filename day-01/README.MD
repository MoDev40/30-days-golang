# Day 1: Variables and types

## Part 1: Read (10 minutes)

**A Go program** starts with `package main`, and execution begins at `func main()`. `import` brings in other packages, such as `fmt` for printing.

**Variables** can be declared in two ways:

```go
var age int = 25   // explicit type
city := "Hargeisa" // type inferred, only inside functions
```

**The basic types** you need today are `int` (whole numbers), `float64` (decimals), `string` (text) and `bool` (true or false).

**Go is strict.** It won't mix `int` and `float64` without a conversion, and an unused variable or import stops the program from compiling.

## Part 2: Example (20 minutes)

Set up your project. If you can't install Go yet, use go.dev/play in your browser.

```bash
mkdir day01
cd day01
go mod init day01
```

Create `main.go`. Type each step inside it, then run `go run .` after each one.

**Step 1: print something**

```go
package main

import "fmt"

func main() {
	fmt.Println("Day 1: my first Go program")
}
```

**Step 2: add variables** inside `main`, below the first print.

```go
	item := "Notebook"
	quantity := 3
	price := 2.50
	inStock := true

	fmt.Println(item, quantity, price, inStock)
```

**Step 3: check the types.** `%v` prints a value and `%T` prints its type.

```go
	fmt.Printf("%v is %T\n", item, item)
	fmt.Printf("%v is %T\n", quantity, quantity)
	fmt.Printf("%v is %T\n", price, price)
	fmt.Printf("%v is %T\n", inStock, inStock)
```

**Step 4: calculate.** `quantity` is an `int`, so convert it first.

```go
	total := float64(quantity) * price
	fmt.Printf("Total: $%.2f\n", total) // Total: $7.50
```

**Step 5: break it on purpose.** Change the calculation to `quantity * price`, run it, and read the error. Then fix it.

## Part 3: Practice (30 minutes)

1. **Profile card:** store your name, age, city and whether you're a student, then print one line for each. (5 min)
2. **Temperature:** convert 37.5 °C to Fahrenheit using `f := c*9/5 + 32`. You should get 99.5. (10 min)
3. **Bill splitter:** a bill of 47.80 gets a 10% tip and is split between 3 people. Print each share with 2 decimals. You should get 17.53. (15 min)
