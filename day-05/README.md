# Day 5: Functions and errors

## Part 1: Read (10 minutes)

**A function** takes inputs and can return results. The types come after the names:

```go
func add(a int, b int) int {
	return a + b
}
```

**Go can return more than one value.** By convention, a function that can fail returns an `error` last. `nil` means nothing went wrong, and you check it right away.

**`defer`** delays a call until the surrounding function ends.

## Part 2: Example (20 minutes)

Create a `day05` folder, run `go mod init day05`, and start `main.go` with:

```go
package main

import (
	"errors"
	"fmt"
)
```

**Step 1: return one value**

```go
func total(qty int, price float64) float64 {
	return float64(qty) * price
}

func main() {
	fmt.Println(total(2, 6.0)) // 12
}
```

**Step 2: return a value and an error.** Add this above `main`:

```go
func order(qty int, price float64) (float64, error) {
	if qty <= 0 {
		return 0, errors.New("quantity must be positive")
	}
	return total(qty, price), nil
}
```

**Step 3: check the error.** Add this inside `main`:

```go
	bill, err := order(0, 6.0)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Bill:", bill)
	}
```

Run it, then change `0` to `3` and run it again.

**Step 4: use `defer`.** Make this the first line of `main`, and notice when it prints:

```go
	defer fmt.Println("Thank you, come again")
```

## Part 3: Practice (30 minutes)

1. **`minMax(a, b int) (int, int)`:** return the smaller number first. `minMax(9, 4)` gives `4 9`. (5 min)
2. **`factorial(n int) (int, error)`:** `factorial(5)` gives `120`, `factorial(0)` gives `1`, and negative numbers give an error. (15 min)
3. **`apply(n int, f func(int) int) int`:** write a `double` function and pass it in. `apply(5, double)` gives `10`. (10 min)

**Hint for number 3:** `f` is a function you received, so call it like any other: `f(n)`.
