package main

import "fmt"

func main() {
	items := make([]string, 3)

	fmt.Scan(&items[0], &items[1], &items[2])

	fmt.Println(items)
	fmt.Printf("%d, %d\n", len(items), cap(items))

	for {
		var command string
		fmt.Scan(&command)

		if command == "exit" {
			break
		}

		var item string
		fmt.Scan(&item)

		switch command {
		case "add":
			items = append(items, item)

		case "delete":
			for i, value := range items {
				if value == item {
					items = append(items[:i], items[i+1:]...)
					break
				}
			}

		default:
			fmt.Println("Unknown command")
			continue
		}

		fmt.Println(items)
		fmt.Printf("%d, %d\n", len(items), cap(items))
	}
}
