/**
 * @author Miles Aube
 * @version 1.0.0
 * @date 2025-12-06
 * @fileoverview This program prints all integers between a starting and ending value.
 */

package main

import (
	"fmt"
)

func main() {

	// get user input
	var startValue int
	var endValue int

	fmt.Print("Enter Start Value: ")
	fmt.Scan(&startValue)

	fmt.Print("Enter End Value: ")
	fmt.Scan(&endValue)

	// check if input is correct
	for endValue < startValue {
		fmt.Print("Sorry, your ending value must be larger than your starting value. Enter another ending value: ")
		fmt.Scan(&endValue)
	}

	// set variables
	counter := 0
	output := ""

	// create loop
	for counter = startValue; counter <= endValue; counter = counter + 1 {
		output = output + fmt.Sprint(counter, " ")
	}

	// display results
	fmt.Println(output)
}