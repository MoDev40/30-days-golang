package main

import (
	"fmt"
	"math/rand"
	"strings"
)

func warmUp() {
	for i:=1;i<= 15;i++ {
		if i % 2 == 0{
			fmt.Println("Even:",i)
			}else {
			fmt.Println("Odd:",i)
		}
	}
}

func getStars(n int) string {
	var star strings.Builder
	i := 0
	for i < n {
		i++
		star.WriteString("*")
	}
	return star.String()
}

func starTriangle(){
	for i:=1;i<=5;i++ {
		star := getStars(i)
		fmt.Println(star)
	}
}

func guessGame(){
	secret := rand.Intn(100) + 1
	attempts := 0
	fmt.Println("----Gues the secret number between 1 to 100-----")
	for {
		if attempts >= 7 {
			fmt.Println("Game over you reached max attempts:",attempts)
			break
		}
		attempts ++
		var guess int
		fmt.Print("Enter a number: ")
		fmt.Scan(&guess)
		if guess == secret{
		  fmt.Println("Game over you win:",secret)
			break
		}
		switch{
		case guess > secret:
			fmt.Println("Your guess is Higher")
		case guess < secret:
			fmt.Println("Your guess is Lower")
		}
	}
}

func primes(){
	count := 0

	for n := 2; n <= 99; n++ {
		isPrime := true

		for d := 2; d < n; d++ {
			if n%d == 0 {
				isPrime = false
				break
			}
		}

		if isPrime {
			fmt.Print(n, " ")
			count++
		}
	}

	fmt.Printf("\nTotal primes found: %d\n", count)
}

func main(){
	warmUp()
	starTriangle()
	primes()
	guessGame()
}