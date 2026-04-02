package main

import "fmt"

//slice -> dynamic
// most used construct in go
// useful methods
func main(){

	var nums []int
	// uninitialized slice is nil
	fmt.Println(nums)
	fmt.Println(nums==nil)
	fmt.Println(len(nums))

	// num :=[]int{}


	// var num = make([]int, 2,5)

	// fmt.Println(num)

	// num = append(num, 1)
	// num = append(num, 2)
	// num = append(num, 3)
	// num = append(num, 4)

	// num[0] = 5
	// num[1] = 6

	// capacity -> maximum numbers of elements can fit
	// fmt.Println(cap(num))
	// fmt.Println(num)

	// copy function
	// var num = make([]int, 0,5)
	// num = append(num, 2)
	// var num2 = make([]int, len(num))

	// copy(num2, num)
	// fmt.Println(num, num2)

	 var num = []int{1,2,3}

	fmt.Println(num[0:2])
	fmt.Println(num[:1])

	var data = [][]int{{1,2,3}, {4,5,6}}
	fmt.Println(data)
	
}