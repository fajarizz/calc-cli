package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	var input1 int
	var input2 int
	var operation int
	var result int
	var nextStep int
	var isCalculating bool = true

	input1 = readInt("Enter number: ")

	operation = chooseOperation(operation)

	result = operationFunc(input1, input2, operation, result)

	for isCalculating {
		fmt.Println("What would you do next")
		fmt.Println("1. Calculate")
		fmt.Println("2. Show result")
		nextStep = readInt("Enter choice: ")

		switch nextStep {
		case 1:
			operation = chooseOperation(operation)
			result = operationFunc(result, input2, operation, result)
		case 2:
			isCalculating = false
		}
	}

	fmt.Println("Result: ", result)
}

func operationFunc(input1 int, input2 int, operation int, result int) int {
	switch operation {
	case 1:
		input2 = readInt("Enter second number: ")
		result = add(input1, input2)
		fmt.Printf("Current Operation: %v + %v = %v\n", input1, input2, result)
	case 2:
		input2 = readInt("Enter second number: ")
		result = sub(input1, input2)
		fmt.Printf("Current Operation: %v - %v = %v\n", input1, input2, result)
	case 3:
		input2 = readInt("Enter second number: ")
		result = mul(input1, input2)
		fmt.Printf("Current Operation: %v * %v = %v\n", input1, input2, result)
	case 4:
		input2 = readInt("Enter second number: ")
		if input2 != 0 {
			result = div(input1, input2)
			fmt.Printf("Current Operation: %v / %v = %v\n", input1, input2, result)
		} else {
			fmt.Println("Cant be divided by 0")
		}
	default:
		fmt.Println("Invalid operation")
		os.Exit(1)
	}

	return result
}

func chooseOperation(operation int) int {
	fmt.Println("What operation would you like to perform?")
	fmt.Println("1. Add")
	fmt.Println("2. Subtract")
	fmt.Println("3. Multiply")
	fmt.Println("4. Divide")
	operation = readInt("Enter number operation: ")
	return operation
}

var in = bufio.NewReader(os.Stdin)

func readInt(prompt string) int {
	for {
		fmt.Print(prompt)
		line, err := in.ReadString('\n')
		if err != nil {
			_, err := fmt.Fprintln(os.Stderr, "Error reading input:", err)
			if err != nil {
				return 0
			}
			os.Exit(1)
		}
		line = strings.TrimSpace(line)
		v, err := strconv.Atoi(line)
		if err != nil {
			fmt.Println("Please enter a number")
			continue
		}
		return v
	}
}

func add(x int, y int) int {
	return x + y
}
func sub(x int, y int) int {
	return x - y
}
func mul(x int, y int) int {
	return x * y
}
func div(x int, y int) int {
	return x / y
}
