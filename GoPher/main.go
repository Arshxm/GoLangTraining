package main

import (
	"fmt"
	"sort"
)

func main() {

	var n int
	fmt.Scan(&n)

	votes := make(map[string]int)

	for i := 0; i < n; i++ {
		var name string
		fmt.Scan(&name)

		votes[name]++
	}

	winner := ""

	maxVotes := 0

	for name, count := range votes {
		if count > maxVotes || (count == maxVotes && name < winner) {
			maxVotes = count
			winner = name
		}
	}

	names := make([]string, 0, len(votes))

	for name := range votes {
		names = append(names, name)
	}

	sort.Slice(names, func(i, j int) bool {
		return votes[names[i]] > votes[names[j]]
	})

	for _, name := range names {
		count := votes[name]

		fmt.Printf("%s: %d\n", name, count)

		if count > maxVotes {
			maxVotes = count
			winner = name
		}
	}

	fmt.Println(winner)
}
