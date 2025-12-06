/**
 * @author Miles Aube
 * @version 1.0.0
 * @date 2025-12-06
 * @fileoverview This program prints all integers between a starting and ending value.
 */

// get user input
let startValue: number = Number(prompt("Enter Start Value:"));
let endValue: number = Number(prompt("Enter End Value:"));

// check if input is correct
while (endValue < startValue) {
  endValue = Number(prompt("Sorry, your ending value must be larger than your starting value.  Enter another ending value:"));
}

// set variables
let counter: number = 0;
let output: string = "";

// create for loop
for (counter = startValue; counter <= endValue; counter = counter + 1) {
  output = output + counter + " ";
}

// display results
console.log(output);