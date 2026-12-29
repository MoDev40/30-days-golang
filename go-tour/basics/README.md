## Packages

Every Go program is made up of packages.

Programs start running in package main.

This program is using the packages with import paths `"fmt"` and `"math/rand"`.

By convention, the package name is the same as the last element of the import path. For instance, the `"math/rand"` package comprises files that begin with the statement `package rand`.

## Imports

This code groups the imports into a parenthesized, `"factored"` import statement.

```go
import (
	"fmt"
	"math"
	"math/rand"
)
```

You can also write multiple import statements, like:

```go
import "fmt"
import "math"
```

But it is good style to use the `"factored"` import statement.

### Exported names

In Go, a name is exported if it begins with a capital letter. For example, Pizza is an exported name, as is Pi, which is exported from the math package.

pizza and pi do not start with a capital letter, so they are not exported.

When importing a package, you can refer only to its exported names. Any "unexported" names are not accessible from outside the package.

Run the code. Notice the error message.

```go
	fmt.Println("Pi: ",math.pi)
	// fmt.Println("Pi:",math.Pi)

```

To fix the error, rename `math.pi` to `math.Pi` and try it again.

## Functions

A function can take zero or more arguments.
In this example, add takes two parameters of type `int`.

```go
func add(x int, y int) int {
	return x + y
}
```

Notice that the type comes after the variable name.

[For more about why types look the way they do, see the article on Go's declaration syntax.](https://go.dev/blog/declaration-syntax)

When two or more consecutive named function parameters share a type, you can omit the type from all but the last.

In this example, we shortened

```go
x int, y int
```

to

```go
x, y in
```

```go
func subtract(x,y int) int {
	return x - y
}
```

## Multiple results

A function can return any number of results.

The swap function returns two strings.

```go
func swap(x,y string) (string,string) {
	return y,x
}

a,b := swap("Hello","World")
```
