package main

import (
	"fmt"
	"sort"
)

func main() {
	var list = []string{"1", "2"}
	fmt.Println(list)


	list = append(list, "3")
	fmt.Println(list)

	list = append(list[2:])
	fmt.Println(list)


	list2 := make([]int, 4);

	list2[0] = 1;
	list2[1] = 2;
	list2[2] = 3;
	list2[3] = 4;
	fmt.Println(list2);

	list2 = append(list2, 7, 6, 5)
	fmt.Println(list2);

	fmt.Println(sort.IntsAreSorted(list2))

	sort.Ints(list2)

	fmt.Println(sort.IntsAreSorted(list2))
	fmt.Println(sort.IntsAreSorted(list2))


}