package main

import "fmt"

func temprature() {
	celsius  := 37.5
	fahrenheit :=  (celsius  * 1.8) + 32
	fmt.Printf("\nFahrenheit: %v°F",fahrenheit)
}

func splitter(){
	bill := 47.80
	people := 3
	tip_percentage := 0.1

	total_amount := (bill * tip_percentage) + bill
	payable_amount := total_amount / float64(people)

	fmt.Printf("\nTotal to pay each: $%.2f",payable_amount)
}

func profile(){
	name := "Muktar"
	age := 24
	city := "Paris"
	isStudent := false

	fmt.Println(name,age,city,isStudent)
	fmt.Printf("My name is: %v\n",name)
	fmt.Printf("I live in %v\n",city)
	fmt.Printf("I am %v years old",age)
}

func main() {
	fmt.Println("Day 1: my first Go program")
	item := "Notebook"
	quantity := 3
	price := 2.50
	inStock := true

	// fmt.Println(item,quantity,price,inStock)
	fmt.Printf("%v is %T\n",item,item)
	fmt.Printf("%v is %T\n",quantity,quantity)
	fmt.Printf("%v is %T\n",price,price)
	fmt.Printf("%v is %T\n",inStock,inStock)

	total := float64(quantity) * price

	fmt.Printf("Total: $%.2f\n",total)
	
	profile()
	temprature()
	splitter()
}