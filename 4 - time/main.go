package main

import (
	"fmt"
	"time"
)

func main() {
	currentTime := time.Now();

	fmt.Println("Current time: ", currentTime);

	formattedTime := currentTime.Format("15:04:05")
	formattedDate := currentTime.Format("01-02-2006")
	formattedDay := currentTime.Format("Monday")
	fmt.Println("Formatted time: ", formattedTime);
	fmt.Println("formatted date: ", formattedDate);
	fmt.Println("formatted day: ", formattedDay);
}