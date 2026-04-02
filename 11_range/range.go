package main

import "fmt"

// iterating over data structures
func main(){

	nums := []int{4,7,9}

	sum := 0

	for _, num := range nums {
		sum = sum + num
		
	}


	fmt.Println(sum)

	num := []int{9,8,7}

	for i, n := range num {
		fmt.Println(n, i)
	}

	m := map[string]int{"age":24, "price":300}

	for k, v := range m {
		fmt.Println(k, v)
	}

	// unicode code point rune
	// starting byte of rune
	for i, c := range "golang"{
		fmt.Println(i, c)
	}

}