package main

import (
	"fmt"
)

func main() {
	fmt.Println("Hello, enter the amoung of change you owe")
	var change float32
	var twenty, ten, five, dollar, quarter, dime, nickel, penny int
	for {
		fmt.Scan(&change)
		change = change * 100
		twenty = int(change / 2000)
		fmt.Println("Twenty dollar bills required: ", twenty)
		change = change - float32(2000*twenty)
		ten = int(change / 1000)
		fmt.Println("Ten dollar bills required: ", ten)
		change = change - float32(1000*ten)
		five = int(change / 500)
		fmt.Println("Five dollar bills required: ", five)
		change = change - float32(500*five)
		dollar = int(change / 100)
		fmt.Println("Dollar bills required: ", dollar)
		change = change - float32(100*dollar)
		quarter = int(change / 25)
		fmt.Println("Quarters required: ", quarter)
		change = change - (25 * float32(quarter))
		dime = int(change / 10)
		fmt.Println("Dimes required: ", dime)
		change = change - (10 * float32(dime))
		nickel = int(change / 05)
		fmt.Println("Nickels required: ", nickel)
		change = change - (05 * float32(nickel))
		penny = int(change / 1)
		fmt.Println("Pennies required: ", penny)

	}
}
