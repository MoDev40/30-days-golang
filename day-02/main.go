package main

import "fmt"

func order(){
	name := "Pizza"
	quantity := 2
	price := 6.0
	description := "with chicken,chips and free lemonade."
	total := float64(quantity) * price
	fmt.Println("Your order is:",quantity,name,description)
	fmt.Printf("The total price is: $%.2f",total)
}

func timeConverter(){
	totalSeconds  := 10000
	hour := totalSeconds / 3600
	remainder := totalSeconds  % 3600
	fmt.Print("\nWhat is remainder after hours: ",remainder) // totalSeconds % 3600 stands for 10,000 - 7,200 = 2,800
	minutes := remainder / 60
	fmt.Print("\nWhat is remainder after minutes: ",remainder % 60) // (totalSeconds % 3600) % 60 stands for 2,800 - 2,760 = 40
	seconds := remainder % 60
	fmt.Printf("\n%vh,%vm,%vs",hour,minutes,seconds)
}


func bmiCalculator() {
	weight := 70.0
	height := 1.75
	bmi := weight / (height * height)
	fmt.Printf("\nBMI: %.1f",bmi)
}

func swap() {
	a := "tea"
	// b := 42
	b := "coffee"
	fmt.Printf("\n%v is %T",a,a)
	fmt.Printf("\n%v is %T",b,b)
	a,b = b,a
	fmt.Print("\n---------------------")
	fmt.Printf("\n%v is %T",a,a)
	fmt.Printf("\n%v is %T",b,b)
	// Why did the first swap fail? because you can't swap int and string you can only swap same data types
	// What is the difference between := and =? := Creates a new variable and assigns a value and = Updates the value of an existing variable.
}

func main () {
	order()
	timeConverter()
	bmiCalculator()
	swap()

	// Why does 7 / 2 give 3?
	fmt.Printf("\nWhy does 7 / 2 give %v?",7/2) // Beacuse we devide both as int and it drops the decimals and returns int
	fmt.Printf("\nWhat about float64(7) / float64(2) %v",float64(7)/float64(2))
}