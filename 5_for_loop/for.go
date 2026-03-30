package main

import "fmt"


func main(){

	// i:=1

	// for i<=3{
	// 	println(i)
	// 	i=i+1
	// }

	// classic for loop
	// for i:=0; i<9; i++ {
	// 	// break

	// 	if i==2{
	// 		continue
	// 	}
	// 	fmt.Println(i)
	// }

	for i := range 11 {
		fmt.Println(i)
	}
}