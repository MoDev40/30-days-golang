package main

import (
	"errors"
	"fmt"
)

func total(qty int, price float64) float64 {
	return float64(qty) * price
}

func order(qty int, price float64) (float64, error) {
	if qty <= 0 {
		return 0, errors.New("quantity must be positive")
	}
	return total(qty, price), nil
}

func minMax(a, b int) (int, int) {
	if a < b {
		return a, b
	}
	return b, a
}

func factorial(n int) (int, error) {
	switch {
	case n < 0:
		return 0, errors.New("number must not be negative")
	case n == 0:
		return 1, nil
	case n > 20:
		return 0, errors.New("number too large")
	}
	fact, err := factorial(n - 1)
	if err != nil {
		return 0, err
	}
	total := n * fact
	return total, nil
}

func apply(n int, f func(int) int) int {
	return f(n)
}

func double(n int) int {
	return n * 2
}

func main() {
	defer fmt.Println("Thank you, come again")
	qty := 1
	price := 18.0
	bill, err := order(qty, price)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Bill:", bill)
	}
	a, b := minMax(109, 9)
	fmt.Println("Min:", a, "Max:", b)
	fact, er := factorial(25)
	fmt.Println("Factorial:", fact, "Error:", er)
	fmt.Println("Doubled:", apply(5, double))
}
