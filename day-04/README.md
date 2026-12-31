# Day 4: Exercise day

Create a `day04` folder and run `go mod init day04`.

## Warm-up: from memory (10 minutes)

Write a loop from 1 to 15 that prints `Even` or `Odd` next to each number.

## Exercise A: Star triangle (15 minutes)

Print this:

```
*
**
***
****
*****
```

**Hint:** use one loop for the rows and a loop inside it for the stars. `fmt.Print("*")` stays on the same line, and `fmt.Println()` moves to the next.

## Exercise B: Primes below 100 (15 minutes)

A prime is a number above 1 that divides evenly only by 1 and itself.

1. Loop `n` from 2 to 99.
2. Set `isPrime := true`.
3. Try dividing `n` by every number from 2 up to `n-1`.
4. If any divides evenly, set `isPrime = false` and `break`.

You should find **25** primes, starting `2, 3, 5, 7` and ending with `97`.

## Exercise C: Guessing game (20 minutes)

The computer picks a number from 1 to 100, and you guess until you get it. Here are the two new tools:

```go
import (
	"fmt"
	"math/rand"
)

secret := rand.Intn(100) + 1 // 1 to 100

var guess int
fmt.Scan(&guess) // waits for you to type; & lets Scan change guess
```

The last three statements belong inside a function.

1. Use a `for` loop with no condition.
2. Print `Higher` or `Lower` after each wrong guess.
3. On a correct guess, print the number of attempts and `break`.

Run this one on your computer, because the Go Playground can't take keyboard input.

**Bonus:** allow only 7 attempts.
