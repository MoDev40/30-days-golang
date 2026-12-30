package main

import "fmt"

func decisionMaking(temp int) {
	if temp > 30 {
		fmt.Printf("Hot: %v°\n",temp)
	}else if temp > 20 {
		fmt.Printf("Warm: %v°\n",temp)
	} else {
		fmt.Printf("Cool: %v°\n",temp)
	}
}

func repeater(){
	
	for i := 1; i <= 5; i++ {
		fmt.Println("Order number is:",i)
	}
	temp := 38
	
	for temp >= 18 {
		decisionMaking(temp)
		temp = temp - 10
	}

	for {
		fmt.Println("Do not remove the break it's an infinite loop")
		break
	}

	money := 10
	for money >= 6 {
		fmt.Println("Bought item. Money left:",money)
		money = money - 3
	}
}

func fizzBuzz(){
	for i:= 1; i <= 15; i++ {
		switch {
		case i % 15 == 0:
			fmt.Println("FizzBuzz",i)
		case i % 3 == 0:
			fmt.Println("Fizz",i)
		case i % 5 == 0:
			fmt.Println("Buzz",i)
		}
	}
}


func evenSum(){
	sum := 0
	for i:= 0; i <= 100; i++ {
		if i % 2 == 0 {
			sum = sum + i
		}
	}
	fmt.Println("Even Sum:",sum)
}

func timesTable(){
	n := 7
	for i:=0;i<=10;i++ {
		times := n * i
		fmt.Printf("%v Times %v = %v\n",n,i,times)
	}
}

func counter(){
	n := 9875321
	i := 0
	for n > 0 {
		n = n / 10
		i++
	}
	fmt.Println("Count loops:",i)
}

func main() {
	decisionMaking(17)
	repeater()
	fizzBuzz()
	evenSum()
	timesTable()
	counter()
}