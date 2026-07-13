package main

import "fmt"

func main() {
	var arr [4]int

	arr[0] = 0
	arr[1] = 1
	// arr[2] = 2
	arr[3] = 3

	fmt.Println(arr); // [0 1 0 3]
	fmt.Println(len(arr)); // 4
}