package main

import (
	"fmt"
)

func main() {
	mp := make(map[string]string)

	mp["JS"] = "Javascript"
	mp["PY"] = "Python"
	mp["RB"] = "Ruby"

	fmt.Println(mp)
	fmt.Println(mp["JS"])

	delete(mp, "JS")
	fmt.Println(mp)
	fmt.Println(mp["JS"])

	for key, value := range mp {
		fmt.Println(key + " = " + value)
	}


}