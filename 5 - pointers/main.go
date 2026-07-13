package main

import "fmt"

func main() {
	var ptr *int
	fmt.Println(ptr)

	myNumber := 25
	var ptrToMyNumber = &myNumber;

	fmt.Println(ptrToMyNumber) // address reference 0x...
	fmt.Println(*ptrToMyNumber) // value

	*ptrToMyNumber = *ptrToMyNumber + 5
	fmt.Println(myNumber); // 30
}