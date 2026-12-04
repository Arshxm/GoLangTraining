package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	n, _ := strconv.Atoi(scanner.Text())

	for i := 0; i < n; i++ {
		scanner.Scan()
		name := scanner.Text()

		scanner.Scan()
		grades := strings.Fields(scanner.Text())

		sum := 0

		for _, grade := range grades {
			num, _ := strconv.Atoi(grade)
			sum += num
		}
		avg := sum / len(grades)

		var rank string

		switch {
		case avg >= 80:
			rank = "Excellent"
		case avg >= 60:
			rank = "Very Good"
		case avg >= 40:
			rank = "Good"
		default:
			rank = "Fair"
		}

		fmt.Println(name, rank)
	}

}
