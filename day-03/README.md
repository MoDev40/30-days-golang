# Day 3: Control flow

## Part 1: Read (10 minutes)

**`if`** needs no parentheses, but it always needs braces. `else` goes on the same line as the closing `}`.

**`for`** is Go's only loop, and it has three common forms:

```go
for i := 0; i < 5; i++ { } // counted
for n > 1 { }              // like "while"
for { }                    // forever, until break
```

**`switch`** runs the first matching case and then stops, so you don't need `break`.

## Part 2: Example (20 minutes)

Create a `day03` folder, run `go mod init day03`, and start with this in `main.go`:

```go
package main

import "fmt"

func main() {
}
```

Add each step inside `main` and run it.

**Step 1: make a decision**

```go
	temp := 31
	if temp > 30 {
		fmt.Println("Hot")
	} else if temp > 20 {
		fmt.Println("Warm")
	} else {
		fmt.Println("Cool")
	}
```

**Step 2: repeat**

```go
	for i := 1; i <= 5; i++ {
		fmt.Println("Order number", i)
	}
```

**Step 3: combine them in FizzBuzz.** `i%3 == 0` means `i` divides evenly by 3.

```go
	for i := 1; i <= 15; i++ {
		switch {
		case i%15 == 0:
			fmt.Println("FizzBuzz")
		case i%3 == 0:
			fmt.Println("Fizz")
		case i%5 == 0:
			fmt.Println("Buzz")
		default:
			fmt.Println(i)
		}
	}
```

**Step 4: break it on purpose.** Move the `i%15` case below the `i%3` case. What prints for 15, and why?

**Step 5: loop with a condition only**

```go
	money := 20
	for money >= 6 {
		money -= 6
		fmt.Println("Bought a pizza, money left:", money)
	}
```

## Part 3: Practice (30 minutes)

1. **Even sum:** add all even numbers from 1 to 100. You should get `2550`. (10 min)
2. **Times table:** print the 7 times table from `7 x 1 = 7` to `7 x 10 = 70`. (5 min)
3. **Digit counter:** count the digits in `9875321` by dividing by 10 in a loop. You should get `7`. (15 min)
