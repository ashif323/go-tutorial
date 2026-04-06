package main

import "fmt"

// by value

// func changeNum(num int) {
// 	num = 5
// 	fmt.Println("in changenum", num)
// }

// by reference
func changeNum(num *int){
	*num = 5
	fmt.Println("in changenum", *num)
}

func main() {

	num := 1

	changeNum(&num)
	fmt.Println("After change in main", num)
}