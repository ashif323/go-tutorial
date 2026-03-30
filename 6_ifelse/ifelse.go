package main

import "fmt"

func main(){

	age := 16

	if age>=18 {
		fmt.Println("person is adult ")
	}else if age >= 12 {
		fmt.Println("person is teenager")
	}else{
		fmt.Println("person is not adult")
	}
}