package main

import (
	"fmt"
)

func add(x, y float64) float64 {
	return x + y
}

func subtract(x, y float64) float64 {
	return x - y
}

func multiply(x, y float64) float64 {
	return x * y
}

func divide(x, y float64) float64 {
	return x / y
}


func main() {
	fmt.Println("I am sigma, and i cool")
	for {
		var choice string
		var first float64
		var second float64
		fmt.Println("Choose calculator option(+,-,/,*):")
		fmt.Scanln(&choice)
		fmt.Println("First arg:")
		fmt.Scanln(&first)
		fmt.Println("Second arg:")
		fmt.Scanln(&second)
		switch choice {
		case "+":
			fmt.Println("Result:",add(first, second))
		case "-":
			fmt.Println("Result:",subtract(first, second))
		case "/":
			fmt.Printf("Result: %.2f\n",divide(first, second))
		case "*":
			fmt.Printf("Result: %.2f\n",multiply(first, second))
		default:
			fmt.Println("Idi nahui")
		}
	}
}