package main

import "fmt"

func main() {
	
	// Create a variable and assigning value
	var myName = "Nelson"
	fmt.Println("My name is", myName)

	// Create a variable with defined type and assigning value
	var name string = "David"
	fmt.Println("Name is", name)

	// Short-hand of create a variable and assigning value
	userName := "Marry"
	fmt.Println("User name =", userName)

	// Create a variable without assigning a value
	var sum int
	fmt.Println("Sum =", sum)

	// Create multiple variable in one line and assgining values
	part1, other := 1, 5
	fmt.Println("Part1 is", part1, "other is", other)

	// Create multiple variable in one line and assgining values
	// but `other`` variable will not be created instead of reassign a new value
	part2, other := 2, 0
	fmt.Println("Part1 is", part2, "other is", other)

	// Assign a new value to existing variable
	sum = part1 + part2
	fmt.Println("Sum =", sum)

	// Create variables and assigning values in block
	var (
		lesson1 = "Lecture"
		lesson2 = "Demo"
	)
	fmt.Println("Lesson1 is", lesson1, "Lesson2 is", lesson2)

	// Create variables and assigning values
	// underscore mean ignore
	world1, world2, _ := "Hello", "World", "!"
	fmt.Println(world1, world2)
}
