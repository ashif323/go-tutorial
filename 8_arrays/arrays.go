package main

import "fmt"

func main() {

//  zeroes value
	var num [4]int

	fmt.Println(len(num))

	// insertion
	num[0] = 1

	fmt.Println(num)

	var vals [4]bool
	vals[2] = true

	fmt.Println(vals)

	var name [5]string

	name[4] = "Ashif"

	fmt.Println(name)


	// declares in single line 
	nums := [4]int {1,2,3,4}

	fmt.Println(nums)

	//2D array

	num2 :=[2][2]int {{3,4},{4,5}}

	fmt.Println(num2)

	// - fixed size, that is predictable
	// - memory optimazation
	// - constant time access
}