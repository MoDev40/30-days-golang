package main

import (
	"fmt"
	"math"
	"math/rand"
)

func add(x int,y int) int {
	return x + y
}

func subtract(x,y int) int {
	return x - y
}

func swap(x,y string) (string,string) {
	return y,x
}

func main() {
	fmt.Println("My favorite number is:",rand.Intn(10))
	fmt.Printf("Now you have %g problems. \n",math.Sqrt(7))
	// fmt.Println("Pi: ",math.pi)
	fmt.Println("Pi:",math.Pi)
	fmt.Println("Addition:",add(10,20))
	fmt.Println("Subtraction:",subtract(30,9))
	a,b := swap("Hello","World")
	fmt.Println("Swapped:",a,b)
}