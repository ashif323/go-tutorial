package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

func getLanguages() (string,string,string, bool){
	return "golang", "java", "javascript", true
}

func processIt(fn func(a int) int){
	fn(1)
}

func process() func(a int) int{
	return func(a int) int{
		return 5
	}
}

func main() {

	// 
	
	fn := process()

	fn(6)

	// result := add(9, 8)
	// fmt.Println(result)
	// fmt.Println(getLanguages())
}