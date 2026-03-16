package inout

import "fmt"

func Calculator() {
	var operation string
	var num1, num2 float64

	fmt.Println("CALCULATOR GO 1.0")
	fmt.Println("====================================")
	fmt.Println("Which operation do you want to perform? (Add, Subtract, Multiply, Division)")
	fmt.Scanf("%s", &operation)
	fmt.Printf("Enter the first number: ")
	fmt.Scanf("%f", &num1)
	fmt.Printf("Enter the second number: ")
	fmt.Scanf("%f", &num2)

	switch operation {
	case "add", "Add":
		fmt.Printf("The sum of %v and %v is %v\n", num1, num2, num1+num2)
	case "sub", "Sub":
		fmt.Printf("The difference of %v and %v is %v\n", num1, num2, num1-num2)
	case "mul", "Mul":
		fmt.Printf("The product of %v and %v is %v\n", num1, num2, num1*num2)
	case "div", "Div":
		fmt.Printf("The quotient of %v and %v is %v\n", num1, num2, num1/num2)

	}
	// var message string="Hello from a module..."
	// price:=125.25

	// fmt.Println(message,price)

}
