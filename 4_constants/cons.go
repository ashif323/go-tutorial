package main

import "fmt"

const age = 23

func main(){
	const name = "Ashif"

	fmt.Println(name)

	const (
		port = 5000
		host = "localhost"
	)
	fmt.Println(port, host)
	fmt.Println(age)
	
}