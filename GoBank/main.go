package main

import "fmt"

func main() {
	var age int = 25
	var income int = 12000000
	var hasBadCredit bool = false

	if age < 18 {
		fmt.Println("Loan rejected: Underage")
	} else if hasBadCredit {
		fmt.Println("Loan rejected: Bad credit history")
	} else if income < 10000000 {
		fmt.Println("Loan rejected: Low income")
	} else {
		fmt.Println("Loan approved")
	}
}
