package main

import "fmt"

// GlobalVar is a global variable
const GlobalVar = "Global Variable"

func main() {
	var myAge int = 25
	var myName string = "John Doe"
	var isStudent bool = true
	var height float64 = 5.9

	fmt.Printf("My name is %s, I am %d years old, my height is %.1f feet, and it is %t that I am a student.\n", myName, myAge, height, isStudent)
}
