package main

import (
	"fmt"

	"go.rumenx.com/assign"
)

func main() {
	drivers := []string{"Ada", "Bo", "Chen"}
	slots := []string{"North", "Center", "South"}
	eta := assign.Ints([][]int64{{8, 4, 7}, {5, 9, 6}, {6, 3, 5}})
	optimal, err := assign.Minimize(eta, assign.Hungarian)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Hungarian %ds\n", optimal.Total())
	for _, pair := range optimal.Pairs() {
		fmt.Printf("  %s -> %s (%ds)\n", drivers[pair[0]], slots[pair[1]], *eta[pair[0]][pair[1]])
	}
}
