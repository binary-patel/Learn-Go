package main

import (
	"fmt"
)

func main() {
	list := []int{1, 2, 3, 4, 5, 6, 7}

	fmt.Println(list)
	for i:=0;i<len(list);i++ {
		fmt.Print(list[i], ", ")
	}
	fmt.Println()

	for index, value := range list {
		fmt.Println(index, " -> ", value)
	}
	fmt.Println()

	// while equivalent

	counter := 5

	for counter > 0 {
		fmt.Print(counter, ", ")
		counter--;
	}

}