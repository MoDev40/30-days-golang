package main

import (
	"fmt"
	"math"
	"math/cmplx"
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

func split(sum int)(x,y int){
	x = sum * 4 / 9
	y = sum - x 
	return
}

var c, python, java bool

func vars() {
	var golang int
	fmt.Println("Vars",golang,python,c,java)
}

func varInitializer(){
	var x,y int = 10,20
	var name = "Hassan"
	var c,java,golang = true,false,"Golang"
	var isBool bool
	isBool = true
	fmt.Println("Var Initializer",x,y,name,c,java,golang,isBool)
}

// k := 10 combile error
var k int = 10

func shortVarDeclaration(){
	var weight int = 90
	kg := 17
	height,length := 1.75,85
	fmt.Println("ShortVarDeclaration",weight,kg,height,length,k)
}

func basicTypes(){
	var (
		toBe bool = true
		maxInt uint64 = 1<<64 - 1
		z complex128 = cmplx.Sqrt(-5 + 12i)
	)
	fmt.Printf("%v is %T\n",toBe,toBe)
	fmt.Printf("%v is %T\n",maxInt,maxInt)
	fmt.Printf("%v is %T\n",z,z)
}

func typeConversion(){
	i := 42
	x := float64(i)
	fmt.Printf("%v is %T\n",x,x)
}

func typeInference(){
	v := 42 // change me to v := 42.0 and see what happens
	fmt.Printf("%v is %T\n",v,v)
}


const Pi = 3.14
func constants() {
	const World = "世界"
	const Truth = true
	fmt.Println("Constants",World,Truth,Pi)
	fmt.Printf("Type: %T Value: %v\n",World,World)
	fmt.Println("Go rules?",Truth)
}

const (
	Big = 1 << 100
	Small = Big >> 99
)

func needInt(x int) int { return x*10 + 1 }
func needFloat(x float64) float64 { return x * 0.1 }

func numericConstants() {
	fmt.Println("Numeric Constants",Small,float64(Big))
	fmt.Println("NeedInt(Small):",needInt(Small))
	fmt.Println("NeedFloat(Small):",needFloat(Small))
	fmt.Println("NeedFloat(Big):",needFloat(Big))
	// fmt.Println("NeedInt(Big):",needInt(Big)) // This will cause an error because Big is too large for an int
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
	fmt.Println(split(17))
	vars()
	varInitializer()
	shortVarDeclaration()
	basicTypes()
	typeConversion()
	typeInference()
	constants()
	numericConstants()
}