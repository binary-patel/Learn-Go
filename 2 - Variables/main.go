package main

import "fmt";


func main() {
	var userName string = "Shubham";
	fmt.Println(userName);
	fmt.Printf("Variable is of type: %T \n", userName);

	var isLoggedIn bool = true;
	fmt.Println(isLoggedIn);
	fmt.Printf("Variable is of type: %T \n", isLoggedIn);

	var uInt8 uint8 = 255;
	fmt.Println(uInt8);
	fmt.Printf("Variable is of type: %T \n", uInt8);

	// default values
	var integerVar int;
	fmt.Println(integerVar);
	fmt.Printf("Variable is of type: %T \n", integerVar);

	var floatVar float32;
	fmt.Println(floatVar);
	fmt.Printf("Variable is of type: %T \n", floatVar);
	
	var stringVar string;
	fmt.Println(stringVar);
	fmt.Printf("Variable is of type: %T \n", stringVar);
	
	var boolVar bool;
	fmt.Println(boolVar);
	fmt.Printf("Variable is of type: %T \n", boolVar);


	// declaration

	var var1 int = 10;
	var var2 = 10;
	var3 := 10;
	fmt.Printf("Var1: %T \n", var1);
	fmt.Printf("Var2: %T \n", var2);
	fmt.Printf("Var3: %T \n", var3);
	
}