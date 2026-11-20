package main

import "fmt"

func main() {
	var command string
	var a, b float64

	for {
		_, err := fmt.Scan(&command)
		if err != nil {
			break
		}

		if command == "exit" {
			fmt.Println("Lab console terminated")
			break
		}

		switch command {
		case "+", "-", "*", "/":
			fmt.Scan(&a, &b)

			switch command {
			case "+":
				fmt.Printf("Result: %.4f\n", a+b)
			case "-":
				fmt.Printf("Result: %.4f\n", a-b)
			case "*":
				fmt.Printf("Result: %.4f\n", a*b)
			case "/":
				if b == 0 {
					fmt.Println("Error: Invalid mixture")
					continue
				}
				fmt.Printf("Result: %.4f\n", a/b)
			}

		default:
			fmt.Println("Unknown command")
			continue
		}
	}
}